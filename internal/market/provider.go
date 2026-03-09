package market

// Provider defines the interface for fetching market data.
type Provider interface {
	// ListTokens returns a list of tokens with market data.
	ListTokens(sort string, limit int) ([]Token, error)

	// GetToken returns detailed info for a single token.
	GetToken(address string) (*Token, error)

	// GetCandles returns candlestick data for a token.
	GetCandles(address string, interval string, limit int) ([]Candle, error)

	// GetRecentTrades returns recent trades for a token.
	GetRecentTrades(address string, limit int) ([]Trade, error)

	// GetBalance returns SOL balance for a public key.
	GetBalance(publicKey string) (float64, error)
}

// TODO: Implement in Week 4
// - HeliusProvider struct
// - Solana RPC calls
// - WebSocket subscription for real-time prices
