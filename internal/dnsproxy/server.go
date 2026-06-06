package dnsproxy

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/miekg/dns"

	"otlocaldns/internal/config"
	"otlocaldns/internal/logger"
)

type Server struct {
	cfg      config.Config
	matcher  *Matcher
	upstream *Upstream
	log      *logger.Logger
}

func NewServer(cfg config.Config, log *logger.Logger) *Server {
	return &Server{
		cfg:      cfg,
		matcher:  NewMatcher(cfg.Rules),
		upstream: NewUpstream(cfg.Upstreams, log),
		log:      log,
	}
}

func (s *Server) Run(ctx context.Context) error {
	mux := dns.NewServeMux()
	mux.HandleFunc(".", s.handleDNS)

	servers := make([]*dns.Server, 0, len(s.cfg.Listen)*2)
	for _, addr := range s.cfg.Listen {
		servers = append(servers,
			&dns.Server{Addr: addr, Net: "udp", Handler: mux},
			&dns.Server{Addr: addr, Net: "tcp", Handler: mux},
		)
	}

	errCh := make(chan error, len(servers))
	var wg sync.WaitGroup
	start := func(server *dns.Server) {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := server.ListenAndServe(); err != nil {
				errCh <- fmt.Errorf("%s DNS server %s: %w", server.Net, server.Addr, err)
			}
		}()
	}

	s.log.Infof("LocalDNS started")
	s.log.Infof("Listen: %s", strings.Join(s.cfg.Listen, ", "))
	s.log.Infof("Upstreams: %s", strings.Join(s.cfg.Upstreams, ", "))
	s.log.Infof("Rules loaded: %d", len(s.cfg.Rules))

	for _, server := range servers {
		start(server)
	}

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		for _, server := range servers {
			_ = server.ShutdownContext(shutdownCtx)
		}
		wg.Wait()
		s.log.Infof("LocalDNS stopped")
		return nil
	case err := <-errCh:
		for _, server := range servers {
			_ = server.Shutdown()
		}
		wg.Wait()
		return err
	}
}

func (s *Server) handleDNS(w dns.ResponseWriter, req *dns.Msg) {
	if len(req.Question) == 0 {
		resp := new(dns.Msg)
		resp.SetRcode(req, dns.RcodeFormatError)
		_ = w.WriteMsg(resp)
		return
	}

	localResp := new(dns.Msg)
	localResp.SetReply(req)
	localResp.Authoritative = true

	allQuestionsMatchedLocalRules := true
	for _, q := range req.Question {
		result := s.matcher.Match(q.Name)
		name := config.NormalizeDomain(q.Name)
		if !result.Matched {
			allQuestionsMatchedLocalRules = false
			break
		}

		qType := dns.TypeToString[q.Qtype]
		if qType == "" {
			qType = fmt.Sprintf("TYPE%d", q.Qtype)
		}

		if q.Qtype != dns.TypeA {
			s.log.Infof("[LOCAL] %s %s -> no local answer matched %s", name, qType, result.Domain)
			continue
		}

		rr := &dns.A{
			Hdr: dns.RR_Header{
				Name:   dns.Fqdn(name),
				Rrtype: dns.TypeA,
				Class:  dns.ClassINET,
				Ttl:    60,
			},
			A: net.ParseIP(result.IP).To4(),
		}
		localResp.Answer = append(localResp.Answer, rr)
		s.log.Infof("[LOCAL] %s A -> %s matched %s", name, result.IP, result.Domain)
	}

	if allQuestionsMatchedLocalRules {
		_ = w.WriteMsg(localResp)
		return
	}

	resp, upstream, err := s.upstream.Exchange(req)
	q := req.Question[0]
	qName := config.NormalizeDomain(q.Name)
	if err != nil {
		s.log.Errorf("upstream query failed for %s: %v", qName, err)
		fail := new(dns.Msg)
		fail.SetRcode(req, dns.RcodeServerFailure)
		_ = w.WriteMsg(fail)
		return
	}

	qType := dns.TypeToString[q.Qtype]
	if qType == "" {
		qType = fmt.Sprintf("TYPE%d", q.Qtype)
	}
	s.log.Infof("[PROXY] %s %s -> upstream %s", qName, qType, upstream)
	_ = w.WriteMsg(resp)
}

func (s *Server) Match(domain string) MatchResult {
	return s.matcher.Match(domain)
}
