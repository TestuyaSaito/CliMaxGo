package trade

// Side represents buy or sell.
type Side string

const (
	Buy  Side = "buy"
	Sell Side = "sell"
)

// PriorityLevel represents priority fee level.
type PriorityLevel string

const (
	PriorityLow    PriorityLevel = "low"
	PriorityMedium PriorityLevel = "medium"
	PriorityHigh   PriorityLevel = "high"
	PriorityCustom PriorityLevel = "custom"
)

// Order represents a trade order before execution.
type Order struct {
	TokenAddress  string
	Side          Side
	AmountSOL     float64 // for buy: SOL to spend; for sell: token amount
	SlippageBPS   int
	PriorityLevel PriorityLevel
	PriorityFee   uint64 // lamports, used when PriorityLevel is Custom
}

// Receipt represents the result of an executed trade.
type Receipt struct {
	TxHash       string
	Status       string // "confirmed" | "failed"
	Side         Side
	TokenAddress string
	AmountIn     float64
	AmountOut    float64
	PriceUSD     float64
	FeeSOL       float64
	PriorityFee  uint64
	Error        string // empty if success
}

// Executor handles trade execution.
type Executor interface {
	// Quote gets a swap quote from Jupiter.
	Quote(order *Order) (*QuoteResult, error)

	// Execute signs and sends the transaction.
	Execute(order *Order, quote *QuoteResult) (*Receipt, error)
}

// QuoteResult holds Jupiter quote response data.
type QuoteResult struct {
	InputMint     string
	OutputMint    string
	InAmount      uint64
	OutAmount     uint64
	PriceImpact   float64
	SlippageBPS   int
	EstimatedFee  float64
	SwapTx        []byte // serialized transaction to sign
}

// TODO: Implement in Week 5
// - JupiterExecutor struct
// - Quote via Jupiter API
// - Local signing via wallet.Signer
// - Transaction send + confirm
// - Retry logic
