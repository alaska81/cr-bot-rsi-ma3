package apiservice

import (
	"context"
	"fmt"
	"sync"
	"time"

	"golang.org/x/sync/errgroup"
	"golang.org/x/sync/singleflight"

	"cr-bot-rsi-ma3/internal/adapters/client"
	"cr-bot-rsi-ma3/internal/app/service/cache"
	"cr-bot-rsi-ma3/internal/pkg"
)

const url = "/public/tickers/%s"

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

type Cache interface {
	Get(key string) (Tickers, bool)
	Set(key string, value Tickers)
}

type APIService struct {
	clt     Client
	timeout time.Duration
	log     Logger

	cache Cache
}

var requestGroup singleflight.Group

func New(clt Client, timeout time.Duration, log Logger) *APIService {
	return &APIService{clt, timeout, log, cache.New[Tickers]()}
}

func (s *APIService) GetExchangesTickers(ctx context.Context, exchanges []string) (map[string]Tickers, error) {
	tickers := make(map[string]Tickers, 0)
	mu := sync.Mutex{}

	eg := errgroup.Group{}

	for _, exchange := range exchanges {
		eg.Go(func() error {
			ticker, err := s.GetTickers(ctx, exchange)
			if err != nil {
				return err
			}

			mu.Lock()
			tickers[exchange] = ticker
			mu.Unlock()

			return nil
		})
	}

	err := eg.Wait()
	if err != nil {
		return nil, fmt.Errorf("apiservice (GetTickers): %s", err.Error())
	}

	return tickers, nil
}

func (s *APIService) GetTickers(ctx context.Context, exchange string) (Tickers, error) {
	if tickers, ok := s.cache.Get(exchange); ok {
		return tickers, nil
	}

	var tickers Tickers

	_, err, _ := requestGroup.Do(exchange, func() (any, error) {
		err := pkg.Retry(ctx, func() error {
			var err error
			tickers, err = s.getTickers(ctx, exchange)
			if err != nil {
				return err
			}

			return nil
		}, s.timeout)

		s.cache.Set(exchange, tickers)

		return tickers, err
	})

	return tickers, err
}

func (s *APIService) getTickers(ctx context.Context, exchange string) (Tickers, error) {
	var ticker Tickers

	url := fmt.Sprintf(url, exchange)
	req := s.clt.GetRequest("GET", url, nil)
	if err := req.Do(ctx, &ticker); err != nil {
		s.log.Errorf("getTickers error: %s", err.Error())
		return ticker, err
	}

	return ticker, nil
}
