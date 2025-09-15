package ohlcvservice

import (
	"context"
	"fmt"
	"sync"
	"time"

	"cr-bot-rsi-ma3/internal/adapters/client"
	"cr-bot-rsi-ma3/internal/app/service/terminal"
	"cr-bot-rsi-ma3/internal/pkg"
)

const (
	url   = "/v2/ohlcv/%s/%s?resolution=%s&to=%d&limit=%d&target=tv"
	limit = 50
)

type Client interface {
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

type OHLCVService struct {
	clt     Client
	timeout time.Duration
	log     Logger
}

func New(clt Client, timeout time.Duration, log Logger) *OHLCVService {
	return &OHLCVService{clt, timeout, log}
}

func (s *OHLCVService) GetCandles(ctx context.Context, configs terminal.RobotsConfigs) (map[string]map[string]OHLCV, error) {
	ohlcvs := make(map[string]map[string]OHLCV, len(configs))
	mu := sync.Mutex{}

	wg := sync.WaitGroup{}

	for _, cfg := range configs {
		ohlcvs[cfg.Exchange] = make(map[string]OHLCV, len(cfg.Markets))
		for _, market := range cfg.Markets {
			wg.Go(func() {
				if err := pkg.Retry(ctx, func() error {
					ohlcv, err := s.getCandles(ctx, cfg.Exchange, market, cfg.Timeframe)
					if err != nil {
						return err
					}

					mu.Lock()
					ohlcvs[cfg.Exchange][market] = ohlcv
					mu.Unlock()

					return nil
				}, s.timeout); err != nil {
					return
				}

			})
		}
	}

	wg.Wait()

	return ohlcvs, nil
}

func (s *OHLCVService) GetCandlesChannel(ctx context.Context, configs terminal.RobotsConfigs) <-chan Pack {
	ch := make(chan Pack)

	go func() {
		s.log.Tracef("GetCandlesChannel begin...")
		wg := sync.WaitGroup{}

		for _, cfg := range configs {
			for _, market := range cfg.Markets {
				wg.Go(func() {
					if err := pkg.Retry(ctx, func() error {
						ohlcv, err := s.getCandles(ctx, cfg.Exchange, market, cfg.Timeframe)
						if err != nil {
							return err
						}

						ch <- Pack{
							Timeframe: cfg.Timeframe,
							Exchange:  cfg.Exchange,
							Market:    market,
							Ohlcv:     ohlcv,
						}

						return nil
					}, s.timeout); err != nil {
						return
					}
				})
			}
		}

		wg.Wait()
		close(ch)
		s.log.Tracef("GetCandlesChannel end...")
	}()

	return ch
}

func (s *OHLCVService) getCandles(ctx context.Context, exchange, market, timeframe string) (OHLCV, error) {
	var ohlcv OHLCV

	url := fmt.Sprintf(url, exchange, market, timeframe, time.Now().Unix(), limit)
	req := s.clt.GetRequest("GET", url, nil)
	if err := req.Do(ctx, &ohlcv); err != nil {
		s.log.Errorf("getCandles error: %s", err.Error())
		return ohlcv, err
	}

	if ohlcv.S != "ok" {
		s.log.Errorf("getCandles status: %s", ohlcv.S)
		return ohlcv, fmt.Errorf("status: %s", ohlcv.S)
	}

	return ohlcv, nil
}
