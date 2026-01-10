package hd

import (
	"crypto/hmac"
	"crypto/sha512"
	"encoding/binary"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"github.com/btcsuite/btcd/btcec/v2"
)

const (
	HardenedOffset = 0x80000000
	
	PurposeBIP44 = 44
	
	CoinTypeETH = 60
	CoinTypeBTC = 0
)

var (
	ErrInvalidPath       = errors.New("invalid derivation path")
	ErrInvalidSeed       = errors.New("invalid seed length")
	ErrDerivationFailed  = errors.New("key derivation failed")
)

type ExtendedKey struct {
	Key       []byte
	ChainCode []byte
	Depth     uint8
	Index     uint32
	IsPrivate bool
}

func NewMasterKey(seed []byte) (*ExtendedKey, error) {
	if len(seed) < 16 || len(seed) > 64 {
		return nil, ErrInvalidSeed
	}

	h := hmac.New(sha512.New, []byte("Bitcoin seed"))
	h.Write(seed)
	sum := h.Sum(nil)

	key := sum[:32]
	chainCode := sum[32:]

	_, err := btcec.PrivKeyFromBytes(key)
	if err != nil {
		return nil, ErrDerivationFailed
	}

	return &ExtendedKey{
		Key:       key,
		ChainCode: chainCode,
		Depth:     0,
		Index:     0,
		IsPrivate: true,
	}, nil
}

func (k *ExtendedKey) Derive(index uint32) (*ExtendedKey, error) {
	if !k.IsPrivate {
		return nil, errors.New("cannot derive from public key")
	}

	var data []byte
	if index >= HardenedOffset {
		data = append([]byte{0x00}, k.Key...)
	} else {
		_, pub := btcec.PrivKeyFromBytes(k.Key)
		data = pub.SerializeCompressed()
	}

	indexBytes := make([]byte, 4)
	binary.BigEndian.PutUint32(indexBytes, index)
	data = append(data, indexBytes...)

	h := hmac.New(sha512.New, k.ChainCode)
	h.Write(data)
	sum := h.Sum(nil)

	childKey := sum[:32]
	childChainCode := sum[32:]

	privKey, _ := btcec.PrivKeyFromBytes(k.Key)
	childPrivKey, _ := btcec.PrivKeyFromBytes(childKey)

	var result btcec.ModNScalar
	result.Add(&privKey.Key, &childPrivKey.Key)

	return &ExtendedKey{
		Key:       result.Bytes()[:],
		ChainCode: childChainCode,
		Depth:     k.Depth + 1,
		Index:     index,
		IsPrivate: true,
	}, nil
}

func (k *ExtendedKey) DerivePath(path string) (*ExtendedKey, error) {
	indices, err := ParsePath(path)
	if err != nil {
		return nil, err
	}

	current := k
	for _, idx := range indices {
		current, err = current.Derive(idx)
		if err != nil {
			return nil, err
		}
	}

	return current, nil
}

func (k *ExtendedKey) PrivateKey() []byte {
	return k.Key
}

func (k *ExtendedKey) PublicKey() []byte {
	_, pub := btcec.PrivKeyFromBytes(k.Key)
	return pub.SerializeCompressed()
}

func ParsePath(path string) ([]uint32, error) {
	path = strings.TrimPrefix(path, "m/")
	if path == "" {
		return nil, nil
	}

	parts := strings.Split(path, "/")
	indices := make([]uint32, 0, len(parts))

	for _, part := range parts {
		hardened := strings.HasSuffix(part, "'") || strings.HasSuffix(part, "h")
		part = strings.TrimSuffix(strings.TrimSuffix(part, "'"), "h")

		idx, err := strconv.ParseUint(part, 10, 32)
		if err != nil {
			return nil, ErrInvalidPath
		}

		index := uint32(idx)
		if hardened {
			index += HardenedOffset
		}

		indices = append(indices, index)
	}

	return indices, nil
}

func BuildPath(purpose, coinType, account, change, index uint32) string {
	return fmt.Sprintf("m/%d'/%d'/%d'/%d/%d",
		purpose, coinType, account, change, index)
}

func EthereumPath(account, index uint32) string {
	return BuildPath(PurposeBIP44, CoinTypeETH, account, 0, index)
}

func BitcoinPath(account, change, index uint32) string {
	return BuildPath(PurposeBIP44, CoinTypeBTC, account, change, index)
}
