package service

import (
	"context"
	"fmt"
	"time"

	"github.com/markcheno/go-talib"

	"cr-bot-rsi-ma3/internal/app/service/apiservice"
	"cr-bot-rsi-ma3/internal/app/service/ohlcvservice"
	"cr-bot-rsi-ma3/internal/app/service/terminal"
)

const retryTimeout = 60 * time.Second

type Service struct {
	ctx          context.Context
	terminal     *terminal.Terminal
	apiService   *apiservice.APIService
	ohlcvService *ohlcvservice.OHLCVService
	log          Logger
}

func New(ctx context.Context, cltTerminal terminal.Client, cltApiService apiservice.Client, cltOhlcvService ohlcvservice.Client, log Logger) *Service {
	return &Service{
		ctx:          ctx,
		terminal:     terminal.New(cltTerminal, retryTimeout, log),
		apiService:   apiservice.New(cltApiService, retryTimeout, log),
		ohlcvService: ohlcvservice.New(cltOhlcvService, retryTimeout, log),
		log:          log,
	}
}

func (s *Service) Rsi(side string) {
	s.log.Infof("Rsi begin...")
	defer s.log.Infof("Rsi end...")

	candles, err := s.getCandels(s.ctx, "rsi", side)
	if err != nil {
		s.log.Errorf("Rsi: error: %s", err)
		return
	}

	ch := make(chan terminal.RobotSignal)
	defer close(ch)

	go s.sendSignal(s.ctx, ch)

	for candle := range candles {
		closes := candle.Ohlcv.C

		if len(closes) < 14 {
			continue
		}

		rsi := talib.Rsi(closes, 14)
		n := len(rsi)

		switch side {
		case "buy":
			if (rsi[n-2] < 30.0 && rsi[n-1] > 30.0 && rsi[n-1] < 37) || (rsi[n-2] < 50.0 && rsi[n-1] > 50.0 && rsi[n-1] < 55.0) {
				ch <- terminal.RobotSignal{
					Type:      "rsi",
					Side:      "buy",
					Timeframe: candle.Timeframe,
					Exchange:  candle.Exchange,
					Market:    candle.Market,
				}
			}
		case "sell":
			if (rsi[n-1] < 50.0 && rsi[n-2] > 50.0) || (rsi[n-1] < 60.0 && rsi[n-2] > 60.0) || (rsi[n-1] < 70.0 && rsi[n-2] > 70.0) {
				ch <- terminal.RobotSignal{
					Type:      "rsi",
					Side:      "sell",
					Timeframe: candle.Timeframe,
					Exchange:  candle.Exchange,
					Market:    candle.Market,
				}
			}
		}
	}
}

func (s *Service) Ma3(side string) {
	s.log.Infof("Ma3 begin...")
	defer s.log.Infof("Ma3 end...")

	candles, err := s.getCandels(s.ctx, "ma3", side)
	if err != nil {
		s.log.Errorf("Ma3: error: %s", err)
		return
	}

	ch := make(chan terminal.RobotSignal)
	defer close(ch)

	go s.sendSignal(s.ctx, ch)

	for candle := range candles {
		closes := candle.Ohlcv.C

		if len(closes) < 20 {
			continue
		}

		shortSMA := talib.Sma(closes, 4)
		ns := len(shortSMA)

		midSMA := talib.Sma(closes, 7)
		nm := len(midSMA)

		longSMA := talib.Sma(closes, 20)
		nl := len(longSMA)

		rsi := talib.Rsi(closes, 14)
		n := len(rsi)

		switch side {
		case "buy":
			if (shortSMA[ns-1] > midSMA[nm-1] && shortSMA[ns-2] < midSMA[nm-2]) && (shortSMA[ns-1] > longSMA[nl-1] && shortSMA[ns-2] < longSMA[nl-2]) {
				ch <- terminal.RobotSignal{
					Type:      "ma3",
					Side:      "buy",
					Timeframe: candle.Timeframe,
					Exchange:  candle.Exchange,
					Market:    candle.Market,
				}
			} else if (shortSMA[ns-1] > longSMA[nl-1] && shortSMA[ns-2] < longSMA[nl-2]) && (rsi[n-1] > rsi[n-2]) && !(shortSMA[ns-3] > longSMA[nl-3] && shortSMA[ns-2] < longSMA[nl-2] && shortSMA[ns-1] > longSMA[nl-1]) {
				ch <- terminal.RobotSignal{
					Type:      "ma3",
					Side:      "buy",
					Timeframe: candle.Timeframe,
					Exchange:  candle.Exchange,
					Market:    candle.Market,
				}
			} else if (shortSMA[ns-1] > midSMA[nm-1] && shortSMA[ns-2] < midSMA[nm-2]) && (shortSMA[ns-1] > longSMA[nl-1] && midSMA[nm-1] > longSMA[nl-1]) && ((rsi[n-1] > 50 && rsi[n-2] <= 50) || (rsi[n-1] > 50 && (rsi[n-2] > rsi[n-3]))) {
				ch <- terminal.RobotSignal{
					Type:      "ma3",
					Side:      "buy",
					Timeframe: candle.Timeframe,
					Exchange:  candle.Exchange,
					Market:    candle.Market,
				}
			}
		case "sell":
			if shortSMA[ns-1] < midSMA[nm-1] && shortSMA[ns-2] > midSMA[nm-2] {
				ch <- terminal.RobotSignal{
					Type:      "ma3",
					Side:      "sell",
					Timeframe: candle.Timeframe,
					Exchange:  candle.Exchange,
					Market:    candle.Market,
				}
			} else if shortSMA[ns-1] < longSMA[nl-1] && shortSMA[ns-2] > longSMA[nl-2] {
				ch <- terminal.RobotSignal{
					Type:      "ma3",
					Side:      "sell",
					Timeframe: candle.Timeframe,
					Exchange:  candle.Exchange,
					Market:    candle.Market,
				}
			}
		}
	}
}

func (s *Service) getCandels(ctx context.Context, typeRobot, side string) (candles <-chan ohlcvservice.Pack, err error) {
	cfg, err := s.terminal.GetRobotsConfigs(ctx, typeRobot, side)
	if err != nil {
		return nil, fmt.Errorf("getData [typeRobot: %s]: error: %s", typeRobot, err.Error())
	}

	return s.ohlcvService.GetCandlesChannel(ctx, cfg), nil
}

func (s *Service) sendSignal(ctx context.Context, ch <-chan terminal.RobotSignal) {
	for {
		select {
		case <-ctx.Done():
			return
		case signal, ok := <-ch:
			if !ok {
				return
			}

			s.log.Tracef("signal received: %+v", signal)
			tickers, err := s.apiService.GetTickers(s.ctx, signal.Exchange)
			if err != nil {
				s.log.Errorf("sendSignals (GetTickers): %s", err)
				continue
			}

			if signal.Side == "buy" {
				signal.Price = tickers[signal.Market].Ask
			} else {
				signal.Price = tickers[signal.Market].Bid
			}

			if err := s.terminal.SendSignal(s.ctx, signal); err != nil {
				s.log.Errorf("SendSignal: %s", err)
				continue
			}

			s.log.Infof("sendSignals: %+v", signal)
		}
	}
}
