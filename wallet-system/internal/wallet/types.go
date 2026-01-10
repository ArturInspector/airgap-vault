package wallet

import (
	"github.com/shopspring/decimal"
)

type ChainType string

const (
	ChainEthereum ChainType = "ethereum"
	ChainBitcoin  ChainType = "bitcoin"
)

type AddressType string

const (
	AddressTypeDeposit    AddressType = "deposit"
	AddressTypeHot        AddressType = "hot"
	AddressTypeCold       AddressType = "cold"
	AddressTypeChange     AddressType = "change"
)

type Address struct {
	Chain          ChainType
	Address        string
	DerivationPath string
	Type           AddressType
	Index          uint32
	IsUsed         bool
}

type Balance struct {
	Chain     ChainType
	Address   string
	Amount    decimal.Decimal
	Confirmed bool
}

type UTXO struct {
	TxID   string
	Vout   uint32
	Amount decimal.Decimal
	Script []byte
}
