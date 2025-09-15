package terminal

import "encoding/json"

type Markets []string

func (m *Markets) UnmarshalJSON(data []byte) error {
	var str string
	if err := json.Unmarshal(data, &str); err != nil {
		return err
	}

	var arr []string
	if err := json.Unmarshal([]byte(str), &arr); err != nil {
		return err
	}

	*m = arr

	return nil
}

type RobotsConfig struct {
	Timeframe string  `json:"timeframe"`
	Exchange  string  `json:"exchange"`
	Markets   Markets `json:"markets"`
}

type RobotsConfigs []RobotsConfig

type RobotSignal struct {
	Type      string  `json:"type"`
	Timeframe string  `json:"timeframe"`
	Side      string  `json:"side"`
	Exchange  string  `json:"exchange"`
	Market    string  `json:"market"`
	Price     float64 `json:"price"`
}

func getConfigURL(side string) string {
	switch side {
	case "buy":
		return "/robots/config/active"
	case "sell":
		return "/robots/config/sell"
	}
	return ""
}

func getOrdersPackURL(side string) string {
	switch side {
	case "buy":
		return "/robots/orders/pack/buy"
	case "sell":
		return "/robots/orders/pack/sell"
	}
	return ""
}
