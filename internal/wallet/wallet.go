package wallet

// Wallet represents a local Solana wallet.
// Private key never leaves the local machine.
type Wallet struct {
	PublicKey  string
	privateKey []byte // zeroed after use
	locked     bool
}

// Manager handles wallet creation, import, lock/unlock.
type Manager interface {
	// Create generates a new Solana keypair and encrypts it with password.
	Create(password string) (*Wallet, error)

	// Import imports a raw private key (base58) and encrypts it with password.
	Import(privateKeyBase58 string, password string) (*Wallet, error)

	// Unlock decrypts the keystore with password and loads the wallet.
	Unlock(password string) (*Wallet, error)

	// Lock zeroes the private key in memory and locks the wallet.
	Lock() error

	// ChangePassword re-encrypts the keystore with a new password.
	ChangePassword(oldPassword, newPassword string) error

	// IsLocked returns whether the wallet is currently locked.
	IsLocked() bool

	// PublicKey returns the wallet's public key (available even when locked).
	PublicKey() string
}
