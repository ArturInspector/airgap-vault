package ethereum

import (
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
	
	"github.com/mervey/wallet-system/internal/wallet/hd"
)

func DeriveAddress(masterKey *hd.ExtendedKey, account, index uint32) (common.Address, string, error) {
	path := hd.EthereumPath(account, index)
	
	childKey, err := masterKey.DerivePath(path)
	if err != nil {
		return common.Address{}, "", err
	}
	
	privKey, err := crypto.ToECDSA(childKey.PrivateKey())
	if err != nil {
		return common.Address{}, "", err
	}
	
	address := crypto.PubkeyToAddress(privKey.PublicKey)
	return address, path, nil
}

func PublicKeyToAddress(pubKey []byte) (common.Address, error) {
	if len(pubKey) == 33 {
		pk, err := crypto.DecompressPubkey(pubKey)
		if err != nil {
			return common.Address{}, err
		}
		return crypto.PubkeyToAddress(*pk), nil
	}
	
	if len(pubKey) == 65 {
		pubKey = pubKey[1:]
	}
	
	return common.BytesToAddress(crypto.Keccak256(pubKey)[12:]), nil
}
