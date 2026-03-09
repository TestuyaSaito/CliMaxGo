package portfolio

import "time"

// Position represents a current token holding.
type Position struct {
	TokenAddress string
	TokenSymbol  string
	Amount       float64
	AvgCostUSD   float64
	CurrentPrice float64
	UnrealizedPnL float64
	PnLPercent    float64
}

// Summary represents the overall portfolio state.
type Summary struct {
	TotalValueUSD   float64
	SOLBalance      float64
	UnrealizedPnL   float64
	RealizedPnL     float64
	WinRate         float64
	TotalTrades     int
	WinningTrades   int
	Positions       []Position
}

// HistoryEntry represents a single trade in history.
type HistoryEntry struct {
	TxHash       string
	TokenSymbol  string
	Side         string
	Amount       float64
	PriceUSD     float64
	FeeSOL       float64
	PnLUSD       float64 // realized PnL for sells, 0 for buys
	Timestamp    time.Time
}

// Snapshot represents a portfolio value at a point in time (for asset curve).
type Snapshot struct {
	TotalValueUSD float64
	Timestamp     time.Time
}

// Engine calculates portfolio metrics.
type Engine interface {
	// GetSummary returns current portfolio summary.
	GetSummary() (*Summary, error)

	// GetHistory returns trade history.
	GetHistory(limit int) ([]HistoryEntry, error)

	// GetAssetCurve returns portfolio value snapshots for chart.
	GetAssetCurve(points int) ([]Snapshot, error)

	// RecordTrade records a new trade and updates PnL.
	RecordTrade(entry *HistoryEntry) error
}

// TODO: Implement in Week 4
// - SQLite-backed engine
// - Weighted average cost calculation
// - Realized/unrealized PnL split
// - Win rate calculation
