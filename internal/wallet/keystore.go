package wallet

// Keystore handles encrypted storage of private keys.
//
// Encryption flow:
//   Password → Argon2id → 32-byte key → XChaCha20-Poly1305 → ciphertext
//
// File format (89 bytes total):
//   [version: 1 byte]
//   [salt: 16 bytes]
//   [nonce: 24 bytes]
//   [ciphertext: 48 bytes] (32 key + 16 auth tag)

const (
	keystoreVersion = 1
	saltSize        = 16
	nonceSize       = 24 // XChaCha20-Poly1305

	// Argon2id parameters
	argonTime    = 3
	argonMemory  = 64 * 1024 // 64 MB
	argonThreads = 4
	argonKeyLen  = 32
)

// Keystore manages encrypted private key storage.
type Keystore struct {
	path string
}

// TODO: Implement in Week 2
// - NewKeystore(path string) *Keystore
// - (ks *Keystore) Save(privateKey []byte, password string) error
// - (ks *Keystore) Load(password string) ([]byte, error)
// - (ks *Keystore) Exists() bool
// - deriveKey(password string, salt []byte) []byte
// - zeroMemory(b []byte)
