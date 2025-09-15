package app

import (
	"context"
	"time"

	"cr-bot-rsi-ma3/internal/adapters/client"
	"cr-bot-rsi-ma3/internal/adapters/webserver"
	"cr-bot-rsi-ma3/internal/app/service"
	"cr-bot-rsi-ma3/internal/config"
	"cr-bot-rsi-ma3/internal/logger"
)

type App struct {
	webserver *webserver.Server
}

func New(ctx context.Context) (*App, error) {
	cfg, err := config.GetConfig()
	if err != nil {
		return nil, err
	}

	log, err := logger.GetInstance(
		logger.Config{
			Level: cfg.Logger.Level,
			Path:  cfg.Logger.Path,
			File:  cfg.Logger.File,
		},
	)
	if err != nil {
		return nil, err
	}

	service := service.New(
		ctx,
		client.NewClient(client.Config{
			Url:     cfg.TerminalService.Url,
			Timeout: time.Duration(cfg.TerminalService.Timeout) * time.Second,
			Secret:  cfg.TerminalService.Secret,
		}),
		client.NewClient(client.Config{
			Url:     cfg.APIService.Url,
			Timeout: time.Duration(cfg.APIService.Timeout) * time.Second,
		}),
		client.NewClient(client.Config{
			Url:     cfg.OHLCVService.Url,
			Timeout: time.Duration(cfg.OHLCVService.Timeout) * time.Second,
		}),
		log,
	)

	webserver, err := webserver.New(
		webserver.Config{
			Host:    cfg.Webserver.Host,
			Port:    cfg.Webserver.Port,
			PortTLS: cfg.Webserver.PortTLS,
			Timeout: time.Duration(cfg.Webserver.Timeout) * time.Second,
			CertCrt: cfg.Webserver.CertCrt,
			CertKey: cfg.Webserver.CertKey,
		},
		service,
		log,
	)
	if err != nil {
		return nil, err
	}

	return &App{
		webserver: webserver,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	if err := a.webserver.Start(ctx); err != nil {
		if err != context.Canceled && err != context.DeadlineExceeded {
			return err
		}
	}

	return nil
}
