package dnsproxy

import (
	"fmt"
	"time"

	"github.com/miekg/dns"

	"otlocaldns/internal/logger"
)

type Upstream struct {
	Servers []string
	Timeout time.Duration
	Log     *logger.Logger
}

func NewUpstream(servers []string, log *logger.Logger) *Upstream {
	return &Upstream{
		Servers: servers,
		Timeout: 3 * time.Second,
		Log:     log,
	}
}

func (u *Upstream) Exchange(req *dns.Msg) (*dns.Msg, string, error) {
	var lastErr error
	for _, server := range u.Servers {
		client := &dns.Client{Net: "udp", Timeout: u.Timeout}
		resp, _, err := client.Exchange(req.Copy(), server)
		if err == nil && resp != nil {
			return resp, server, nil
		}
		if err == nil {
			err = fmt.Errorf("empty response")
		}
		lastErr = err
		if u.Log != nil {
			u.Log.Errorf("upstream failed: %s: %v", server, err)
		}
	}
	if lastErr == nil {
		lastErr = fmt.Errorf("no upstream configured")
	}
	return nil, "", lastErr
}
