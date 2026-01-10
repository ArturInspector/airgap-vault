package hd

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"io"
	"os"
	"sync"

	"golang.org/x/crypto/pbkdf2"
	"golang.org/x/crypto/scrypt"
)

var (
	ErrKeystoreLocked    = errors.New("keystore is locked")
	ErrInvalidPassword   = errors.New("invalid password")
	ErrAlreadyExists     = errors.New("keystore already exists")
)

type EncryptedKeystore struct {
	Crypto     CryptoParams `json:"crypto"`
	Version    int          `json:"version"`
	MasterPath string       `json:"master_path"`
}

type CryptoParams struct {
	Cipher       string       `json:"cipher"`
	CipherText   []byte       `json:"ciphertext"`
	CipherParams CipherParams `json:"cipherparams"`
	KDF          string       `json:"kdf"`
	KDFParams    KDFParams    `json:"kdfparams"`
	MAC          []byte       `json:"mac"`
}

type CipherParams struct {
	IV []byte `json:"iv"`
}

type KDFParams struct {
	N       int    `json:"n"`
	R       int    `json:"r"`
	P       int    `json:"p"`
	DKLen   int    `json:"dklen"`
	Salt    []byte `json:"salt"`
}

type Keystore struct {
	mu         sync.RWMutex
	masterKey  *ExtendedKey
	filePath   string
	isUnlocked bool
}

func NewKeystore(filePath string) *Keystore {
	return &Keystore{
		filePath: filePath,
	}
}

func (ks *Keystore) Create(mnemonic, password string) error {
	ks.mu.Lock()
	defer ks.mu.Unlock()

	if _, err := os.Stat(ks.filePath); err == nil {
		return ErrAlreadyExists
	}

	seed, err := MnemonicToSeed(mnemonic, "")
	if err != nil {
		return err
	}

	return ks.encryptAndSave(seed, password)
}

func (ks *Keystore) Unlock(password string) error {
	ks.mu.Lock()
	defer ks.mu.Unlock()

	data, err := os.ReadFile(ks.filePath)
	if err != nil {
		return err
	}

	var encrypted EncryptedKeystore
	if err := json.Unmarshal(data, &encrypted); err != nil {
		return err
	}

	seed, err := ks.decrypt(&encrypted, password)
	if err != nil {
		return err
	}

	masterKey, err := NewMasterKey(seed)
	if err != nil {
		return err
	}

	ks.masterKey = masterKey
	ks.isUnlocked = true
	return nil
}

func (ks *Keystore) Lock() {
	ks.mu.Lock()
	defer ks.mu.Unlock()
	
	ks.masterKey = nil
	ks.isUnlocked = false
}

func (ks *Keystore) DeriveKey(path string) (*ExtendedKey, error) {
	ks.mu.RLock()
	defer ks.mu.RUnlock()

	if !ks.isUnlocked {
		return nil, ErrKeystoreLocked
	}

	return ks.masterKey.DerivePath(path)
}

func (ks *Keystore) IsUnlocked() bool {
	ks.mu.RLock()
	defer ks.mu.RUnlock()
	return ks.isUnlocked
}

func (ks *Keystore) encryptAndSave(seed []byte, password string) error {
	salt := make([]byte, 32)
	if _, err := rand.Read(salt); err != nil {
		return err
	}

	derivedKey, err := scrypt.Key([]byte(password), salt, 262144, 8, 1, 32)
	if err != nil {
		return err
	}

	iv := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, iv); err != nil {
		return err
	}

	block, err := aes.NewCipher(derivedKey[:16])
	if err != nil {
		return err
	}

	cipherText := make([]byte, len(seed))
	stream := cipher.NewCTR(block, iv)
	stream.XORKeyStream(cipherText, seed)

	mac := sha256.Sum256(append(derivedKey[16:], cipherText...))

	encrypted := EncryptedKeystore{
		Version: 1,
		Crypto: CryptoParams{
			Cipher:     "aes-128-ctr",
			CipherText: cipherText,
			CipherParams: CipherParams{
				IV: iv,
			},
			KDF: "scrypt",
			KDFParams: KDFParams{
				N:     262144,
				R:     8,
				P:     1,
				DKLen: 32,
				Salt:  salt,
			},
			MAC: mac[:],
		},
	}

	data, err := json.MarshalIndent(encrypted, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(ks.filePath, data, 0600)
}

func (ks *Keystore) decrypt(encrypted *EncryptedKeystore, password string) ([]byte, error) {
	var derivedKey []byte
	var err error

	params := encrypted.Crypto.KDFParams

	switch encrypted.Crypto.KDF {
	case "scrypt":
		derivedKey, err = scrypt.Key(
			[]byte(password),
			params.Salt,
			params.N,
			params.R,
			params.P,
			params.DKLen,
		)
	case "pbkdf2":
		derivedKey = pbkdf2.Key(
			[]byte(password),
			params.Salt,
			params.N,
			params.DKLen,
			sha256.New,
		)
	default:
		return nil, errors.New("unsupported KDF")
	}

	if err != nil {
		return nil, err
	}

	mac := sha256.Sum256(append(derivedKey[16:], encrypted.Crypto.CipherText...))
	if !compareBytes(mac[:], encrypted.Crypto.MAC) {
		return nil, ErrInvalidPassword
	}

	block, err := aes.NewCipher(derivedKey[:16])
	if err != nil {
		return nil, err
	}

	plaintext := make([]byte, len(encrypted.Crypto.CipherText))
	stream := cipher.NewCTR(block, encrypted.Crypto.CipherParams.IV)
	stream.XORKeyStream(plaintext, encrypted.Crypto.CipherText)

	return plaintext, nil
}

func compareBytes(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	var result byte
	for i := 0; i < len(a); i++ {
		result |= a[i] ^ b[i]
	}
	return result == 0
}
