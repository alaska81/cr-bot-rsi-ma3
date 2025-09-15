package apiservice

type Ticker struct {
	Ask   float64 `json:"ask"`
	Bid   float64 `json:"bid"`
	Open  float64 `json:"open"`
	High  float64 `json:"high"`
	Low   float64 `json:"low"`
	Close float64 `json:"close"`
}

type Tickers map[string]Ticker
