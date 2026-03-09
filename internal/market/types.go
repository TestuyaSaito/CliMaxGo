package market

import "time"

// Token represents a Solana token with market data.
type Token struct {
	Address   string
	Name      string
	Symbol    string
	ImageURI  string
	Price     float64
	Change5m  float64
	Change15m float64
	Change30m float64
	Change1h  float64
	Holders   int
	MarketCap float64
	Volume    float64
	GradPct   float64 // graduation progress percentage
}

// Candle represents a single candlestick data point.
type Candle struct {
	TokenAddress string
	Interval     string // "5m", "15m", "30m", "1h"
	Open         float64
	High         float64
	Low          float64
	Close        float64
	Volume       float64
	Timestamp    time.Time
}

// Trade represents a single trade event.
type Trade struct {
	TxHash    string
	Side      string // "buy" | "sell"
	Amount    float64
	Price     float64
	Timestamp time.Time
}
