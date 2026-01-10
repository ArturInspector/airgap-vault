package hd

import (
	"crypto/rand"
	"errors"

	"github.com/tyler-smith/go-bip39"
)

var (
	ErrInvalidMnemonic  = errors.New("invalid mnemonic phrase")
	ErrEntropyGeneration = errors.New("failed to generate entropy")
)

func GenerateMnemonic(bitSize int) (string, error) {
	if bitSize != 128 && bitSize != 256 {
		bitSize = 256
	}
	
	entropy := make([]byte, bitSize/8)
	if _, err := rand.Read(entropy); err != nil {
		return "", ErrEntropyGeneration
	}
	
	mnemonic, err := bip39.NewMnemonic(entropy)
	if err != nil {
		return "", err
	}
	
	return mnemonic, nil
}

func ValidateMnemonic(mnemonic string) bool {
	return bip39.IsMnemonicValid(mnemonic)
}

func MnemonicToSeed(mnemonic, passphrase string) ([]byte, error) {
	if !ValidateMnemonic(mnemonic) {
		return nil, ErrInvalidMnemonic
	}
	return bip39.NewSeed(mnemonic, passphrase), nil
}
