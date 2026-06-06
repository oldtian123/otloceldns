package service

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sync"

	kservice "github.com/kardianos/service"

	"otlocaldns/internal/config"
	"otlocaldns/internal/dnsproxy"
	"otlocaldns/internal/logger"
)

const (
	Name        = "otlocaldns"
	DisplayName = "Oldtian LocalDNS Service"
	Description = "A lightweight local DNS proxy for custom LAN domain rules."
)

type Options struct {
	ConfigPath string
}

func NewManager(opts Options) (kservice.Service, error) {
	args := []string{"service-run"}
	if opts.ConfigPath != "" {
		abs, err := filepath.Abs(opts.ConfigPath)
		if err != nil {
			return nil, err
		}
		args = append(args, "--config", abs)
	}

	workingDirectory := ""
	if exe, err := os.Executable(); err == nil {
		workingDirectory = filepath.Dir(exe)
	}

	cfg := &kservice.Config{
		Name:             Name,
		DisplayName:      DisplayName,
		Description:      Description,
		Arguments:        args,
		WorkingDirectory: workingDirectory,
		Option: kservice.KeyValue{
			"StartType": "automatic",
		},
	}
	return kservice.New(&program{configPath: opts.ConfigPath}, cfg)
}

func Install(opts Options) error {
	svc, err := NewManager(opts)
	if err != nil {
		return err
	}
	return svc.Install()
}

func Uninstall(opts Options) error {
	svc, err := NewManager(opts)
	if err != nil {
		return err
	}
	return svc.Uninstall()
}

func Start(opts Options) error {
	svc, err := NewManager(opts)
	if err != nil {
		return err
	}
	return svc.Start()
}

func Stop(opts Options) error {
	svc, err := NewManager(opts)
	if err != nil {
		return err
	}
	return svc.Stop()
}

func Restart(opts Options) error {
	if err := Stop(opts); err != nil {
		return err
	}
	return Start(opts)
}

func RunService(configPath string) error {
	svc, err := NewManager(Options{ConfigPath: configPath})
	if err != nil {
		return err
	}
	return svc.Run()
}

type program struct {
	configPath string
	cancel     context.CancelFunc
	done       chan error
	mu         sync.Mutex
}

func (p *program) Start(kservice.Service) error {
	p.mu.Lock()
	defer p.mu.Unlock()

	ctx, cancel := context.WithCancel(context.Background())
	p.cancel = cancel
	p.done = make(chan error, 1)

	go func() {
		p.done <- runServer(ctx, p.configPath, false)
	}()

	return nil
}

func (p *program) Stop(kservice.Service) error {
	p.mu.Lock()
	cancel := p.cancel
	done := p.done
	p.mu.Unlock()

	if cancel != nil {
		cancel()
	}
	if done != nil {
		if err := <-done; err != nil {
			return err
		}
	}
	return nil
}

func RunForeground(ctx context.Context, configPath string) error {
	return runServer(ctx, configPath, true)
}

func runServer(ctx context.Context, configPath string, includeStdout bool) error {
	loaded, err := config.Load(configPath)
	if err != nil {
		return err
	}
	log, err := logger.New(loaded.Config.Log.Level, loaded.Config.Log.File, includeStdout)
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}
	defer log.Close()

	log.Infof("Config: %s", loaded.Path)
	server := dnsproxy.NewServer(loaded.Config, log)
	return server.Run(ctx)
}
