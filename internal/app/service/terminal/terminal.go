package terminal

import (
	"context"
	"fmt"
	"time"

	"cr-bot-rsi-ma3/internal/adapters/client"
	"cr-bot-rsi-ma3/internal/pkg"
)

type Client interface {
	GetSecret() string
	GetRequest(method string, query string, payload any) client.Request
}

type Logger interface {
	Info(args ...any)
	Infof(format string, args ...any)
	Trace(args ...any)
	Tracef(format string, args ...any)
	Error(args ...any)
	Errorf(format string, args ...any)
}

type Terminal struct {
	clt     Client
	timeout time.Duration
	log     Logger
}

func New(clt Client, timeout time.Duration, log Logger) *Terminal {
	return &Terminal{clt, timeout, log}
}

func (t *Terminal) GetRobotsConfigs(ctx context.Context, typeRobot, side string) (RobotsConfigs, error) {
	var (
		token string
		cfg   RobotsConfigs
		err   error
	)

	if err := pkg.Retry(ctx, func() error {
		token, err = t.getToken(ctx)
		return err
	}, t.timeout); err != nil {
		return nil, err
	}

	if err := pkg.Retry(ctx, func() error {
		cfg, err = t.getRobotsConfigs(ctx, typeRobot, side, token)
		return err
	}, t.timeout); err != nil {
		return nil, err
	}

	return cfg, nil
}

func (t *Terminal) getToken(ctx context.Context) (string, error) {
	t.log.Trace("getToken begin...")
	defer t.log.Trace("getToken end...")

	var token string
	req := t.clt.GetRequest("GET", "/login/getServiceToken?secret="+t.clt.GetSecret(), nil)
	err := req.Do(ctx, &token)
	if err != nil {
		t.log.Errorf("getToken error: %s", err.Error())
		return "", fmt.Errorf("terminal (getToken): %s", err.Error())
	}
	return token, nil
}

func (t *Terminal) getRobotsConfigs(ctx context.Context, typeRobot, side, token string) (RobotsConfigs, error) {
	t.log.Tracef("getRobotsConfigs %s begin...", typeRobot)
	defer t.log.Tracef("getRobotsConfigs %s end...", typeRobot)

	var cfg RobotsConfigs
	url := fmt.Sprintf("%s/%s?token=%s", getConfigURL(side), typeRobot, token)
	req := t.clt.GetRequest("GET", url, nil)
	err := req.Do(ctx, &cfg)
	if err != nil {
		t.log.Errorf("getRobotsConfigs error: %s", err.Error())
		return nil, fmt.Errorf("terminal (getRobotsConfigs): %s", err.Error())
	}

	return cfg, nil
}

func (t *Terminal) SendSignal(ctx context.Context, signal RobotSignal) error {
	var (
		token string
		err   error
	)

	if err := pkg.Retry(ctx, func() error {
		token, err = t.getToken(ctx)
		return err
	}, t.timeout); err != nil {
		return err
	}

	return t.sendSignal(ctx, signal, token)
}

func (t *Terminal) sendSignal(ctx context.Context, signal RobotSignal, token string) error {
	t.log.Trace("sendSignal begin...")
	defer t.log.Trace("sendSignal end...")

	url := fmt.Sprintf("%s/%s?token=%s", getOrdersPackURL(signal.Side), signal.Type, token)
	req := t.clt.GetRequest("POST", url, signal)
	err := req.Do(ctx, nil)
	if err != nil {
		t.log.Errorf("sendSignal error: %s", err.Error())
		return fmt.Errorf("terminal (sendSignal) reponse: %s", err.Error())
	}

	return nil
}
