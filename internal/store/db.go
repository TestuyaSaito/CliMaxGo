package store

// DB manages the local SQLite database.
//
// Tables:
//   - trades: trade execution history
//   - portfolio_snapshots: periodic portfolio value snapshots
//   - candle_cache: cached candlestick data
//   - image_cache: downloaded token image paths

// Schema is the SQLite initialization SQL.
const Schema = `
CREATE TABLE IF NOT EXISTS trades (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	token_address TEXT NOT NULL,
	token_symbol TEXT NOT NULL,
	side TEXT NOT NULL CHECK(side IN ('buy', 'sell')),
	amount REAL NOT NULL,
	price_usd REAL NOT NULL,
	fee_sol REAL NOT NULL DEFAULT 0,
	priority_fee INTEGER NOT NULL DEFAULT 0,
	pnl_usd REAL NOT NULL DEFAULT 0,
	tx_hash TEXT UNIQUE NOT NULL,
	status TEXT NOT NULL DEFAULT 'confirmed',
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS portfolio_snapshots (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	total_value_usd REAL NOT NULL,
	sol_balance REAL NOT NULL,
	unrealized_pnl REAL NOT NULL DEFAULT 0,
	realized_pnl REAL NOT NULL DEFAULT 0,
	created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE IF NOT EXISTS candle_cache (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	token_address TEXT NOT NULL,
	interval TEXT NOT NULL,
	open REAL NOT NULL,
	high REAL NOT NULL,
	low REAL NOT NULL,
	close REAL NOT NULL,
	volume REAL NOT NULL DEFAULT 0,
	timestamp DATETIME NOT NULL,
	UNIQUE(token_address, interval, timestamp)
);

CREATE TABLE IF NOT EXISTS image_cache (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	token_address TEXT UNIQUE NOT NULL,
	coin_name TEXT NOT NULL,
	file_path TEXT NOT NULL,
	downloaded_at DATETIME DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX IF NOT EXISTS idx_trades_token ON trades(token_address);
CREATE INDEX IF NOT EXISTS idx_trades_created ON trades(created_at);
CREATE INDEX IF NOT EXISTS idx_candles_token_interval ON candle_cache(token_address, interval);
CREATE INDEX IF NOT EXISTS idx_snapshots_created ON portfolio_snapshots(created_at);
`

// TODO: Implement in Week 4
// - Open(path string) (*DB, error)
// - Migrate() error
// - CRUD methods for each table
