package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Config struct {
	Listen    string    `yaml:"listen"`
	Upstreams []string  `yaml:"upstreams"`
	Rules     []Rule    `yaml:"rules"`
	Log       LogConfig `yaml:"log"`
}

type Rule struct {
	Domain string `yaml:"domain"`
	IP     string `yaml:"ip"`
}

type LogConfig struct {
	Level string `yaml:"level"`
	File  string `yaml:"file"`
}

type Loaded struct {
	Config Config
	Path   string
}

func Load(path string) (Loaded, error) {
	resolved, err := ResolvePath(path)
	if err != nil {
		return Loaded{}, err
	}

	data, err := os.ReadFile(resolved)
	if err != nil {
		return Loaded{}, fmt.Errorf("read config %q: %w", resolved, err)
	}

	cfg := Default()
	if err := yamlUnmarshal(data, &cfg); err != nil {
		return Loaded{}, fmt.Errorf("parse config %q: %w", resolved, err)
	}
	if err := cfg.ApplyDefaultsAndValidate(); err != nil {
		return Loaded{}, err
	}
	if strings.TrimSpace(cfg.Log.File) != "" && !filepath.IsAbs(cfg.Log.File) {
		cfg.Log.File = filepath.Join(filepath.Dir(resolved), cfg.Log.File)
	}

	return Loaded{Config: cfg, Path: resolved}, nil
}

func Default() Config {
	return Config{
		Listen:    "127.0.0.1:53",
		Upstreams: []string{"223.5.5.5:53", "1.1.1.1:53"},
		Log: LogConfig{
			Level: "info",
			File:  "./logs/localdns.log",
		},
	}
}

func ResolvePath(path string) (string, error) {
	if strings.TrimSpace(path) != "" {
		return filepath.Abs(path)
	}

	candidates := []string{}
	if cwd, err := os.Getwd(); err == nil {
		candidates = append(candidates, filepath.Join(cwd, "config.yaml"))
	}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "config.yaml"))
	}

	switch runtime.GOOS {
	case "windows":
		if programData := os.Getenv("ProgramData"); programData != "" {
			candidates = append(candidates, filepath.Join(programData, "LocalDNS", "config.yaml"))
		}
	case "darwin":
		candidates = append(candidates, "/usr/local/etc/localdns/config.yaml")
	default:
		candidates = append(candidates, "/etc/localdns/config.yaml")
	}

	for _, candidate := range candidates {
		if _, err := os.Stat(candidate); err == nil {
			return filepath.Abs(candidate)
		}
	}

	return "", fmt.Errorf("config.yaml not found; checked: %s", strings.Join(candidates, ", "))
}

func (c *Config) ApplyDefaultsAndValidate() error {
	if strings.TrimSpace(c.Listen) == "" {
		c.Listen = "127.0.0.1:53"
	}
	listen, err := normalizeListenAddress(c.Listen)
	if err != nil {
		return fmt.Errorf("invalid listen address: %w", err)
	}
	c.Listen = listen

	if len(c.Upstreams) == 0 {
		c.Upstreams = []string{"223.5.5.5:53", "1.1.1.1:53"}
	}
	if strings.TrimSpace(c.Log.Level) == "" {
		c.Log.Level = "info"
	}

	for i, upstream := range c.Upstreams {
		normalized, err := normalizeAddress(upstream)
		if err != nil {
			return fmt.Errorf("invalid upstream %q: %w", upstream, err)
		}
		c.Upstreams[i] = normalized
	}
	for i, rule := range c.Rules {
		domain := NormalizeDomain(rule.Domain)
		if domain == "" {
			return fmt.Errorf("rule %d has empty domain", i+1)
		}
		if strings.Contains(domain, "*") && (!strings.HasPrefix(domain, "*.") || strings.Contains(strings.TrimPrefix(domain, "*."), "*")) {
			return fmt.Errorf("rule %q uses unsupported wildcard; only *.domain is supported", rule.Domain)
		}
		ip := net.ParseIP(strings.TrimSpace(rule.IP))
		if ip == nil || ip.To4() == nil {
			return fmt.Errorf("rule %q has invalid IPv4 address %q", rule.Domain, rule.IP)
		}
		c.Rules[i].Domain = domain
		c.Rules[i].IP = ip.To4().String()
	}

	return nil
}

func NormalizeDomain(domain string) string {
	domain = strings.TrimSpace(domain)
	domain = strings.TrimSuffix(domain, ".")
	return strings.ToLower(domain)
}

func normalizeAddress(addr string) (string, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "", errors.New("empty address")
	}
	if host, port, err := net.SplitHostPort(addr); err == nil {
		if host == "" || port == "" {
			return "", errors.New("host and port are required")
		}
		return net.JoinHostPort(host, port), nil
	}
	if strings.Count(addr, ":") == 0 {
		return net.JoinHostPort(addr, "53"), nil
	}
	return "", errors.New("address must be host:port")
}

func normalizeListenAddress(addr string) (string, error) {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		return "", errors.New("empty address")
	}
	if host, port, err := net.SplitHostPort(addr); err == nil {
		if port == "" {
			return "", errors.New("port is required")
		}
		return net.JoinHostPort(host, port), nil
	}
	if strings.Count(addr, ":") == 0 {
		return net.JoinHostPort(addr, "53"), nil
	}
	return "", errors.New("address must be host:port")
}
