package ohlcvservice

import (
	"encoding/json"
)

type OHLCV struct {
	T []int64   `json:"t"` // Временные метки
	O []float64 `json:"o"` // Цены открытия
	H []float64 `json:"h"` // Максимальные цены
	L []float64 `json:"l"` // Минимальные цены
	C []float64 `json:"c"` // Цены закрытия
	V []float64 `json:"v"` // Объемы
	S string    `json:"s"` // Статус
}

func (o *OHLCV) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	var ohlcv struct {
		T []int64   `json:"t"`
		O []float64 `json:"o"`
		H []float64 `json:"h"`
		L []float64 `json:"l"`
		C []float64 `json:"c"`
		V []float64 `json:"v"`
		S string    `json:"s"`
	}
	if err := json.Unmarshal([]byte(str), &ohlcv); err != nil {
		return err
	}

	*o = OHLCV{
		T: ohlcv.T,
		O: ohlcv.O,
		H: ohlcv.H,
		L: ohlcv.L,
		C: ohlcv.C,
		V: ohlcv.V,
		S: ohlcv.S,
	}

	return nil
}

type Pack struct {
	Timeframe string
	Exchange  string
	Market    string
	Ohlcv     OHLCV
}
