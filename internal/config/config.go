package config

import (
	"os"
	"path/filepath"
)

type Network string

const (
	Devnet  Network = "devnet"
	Mainnet Network = "mainnet-beta"
)

type Config struct {
	Network Network
	RPC     RPCConfig
	Jupiter JupiterConfig
	Paths   PathsConfig
	Trade   TradeConfig
	Display DisplayConfig
}

type RPCConfig struct {
	Devnet  string
	Mainnet string
}

type JupiterConfig struct {
	APIURL string
}

type PathsConfig struct {
	DataDir    string
	Keystore   string
	Database   string
	ImageCache string
}

type TradeConfig struct {
	DefaultSlippageBPS int
	PriorityFee        PriorityFeeConfig
}

type PriorityFeeConfig struct {
	Low    uint64
	Medium uint64
	High   uint64
}

type DisplayConfig struct {
	Currency string
	Theme    string
}

// DefaultConfig returns the default configuration for devnet.
func DefaultConfig() *Config {
	homeDir, _ := os.UserHomeDir()
	dataDir := filepath.Join(homeDir, ".climaxgo")

	return &Config{
		Network: Devnet,
		RPC: RPCConfig{
			Devnet:  "https://api.devnet.solana.com",
			Mainnet: "", // Set via env CLIMAXGO_RPC_MAINNET
		},
		Jupiter: JupiterConfig{
			APIURL: "https://quote-api.jup.ag/v6",
		},
		Paths: PathsConfig{
			DataDir:    dataDir,
			Keystore:   filepath.Join(dataDir, "keystore.enc"),
			Database:   filepath.Join(dataDir, "climaxgo.db"),
			ImageCache: filepath.Join(dataDir, "cache", "images"),
		},
		Trade: TradeConfig{
			DefaultSlippageBPS: 100,
			PriorityFee: PriorityFeeConfig{
				Low:    10000,
				Medium: 50000,
				High:   200000,
			},
		},
		Display: DisplayConfig{
			Currency: "USD",
			Theme:    "dos",
		},
	}
}

// RPCEndpoint returns the RPC URL for the current network.
func (c *Config) RPCEndpoint() string {
	switch c.Network {
	case Mainnet:
		if env := os.Getenv("CLIMAXGO_RPC_MAINNET"); env != "" {
			return env
		}
		return c.RPC.Mainnet
	default:
		return c.RPC.Devnet
	}
}

// EnsureDirectories creates all required local directories.
func (c *Config) EnsureDirectories() error {
	dirs := []string{
		c.Paths.DataDir,
		c.Paths.ImageCache,
	}
	for _, dir := range dirs {
		if err := os.MkdirAll(dir, 0700); err != nil {
			return err
		}
	}
	return nil
}
