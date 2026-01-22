package airgap

import (
	"crypto/ecdsa"
	"errors"
	"fmt"
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/common/hexutil"
	"github.com/ethereum/go-ethereum/core/types"
)

type EthereumUnsignedTx struct {
	From                    string `json:"from"`
	To                      string `json:"to"`
	ValueWei                string `json:"value_wei"`
	Nonce                   uint64 `json:"nonce"`
	GasLimit                uint64 `json:"gas_limit"`
	MaxFeePerGasWei         string `json:"max_fee_per_gas_wei"`
	MaxPriorityFeePerGasWei string `json:"max_priority_fee_per_gas_wei"`
	ChainID                 int64  `json:"chain_id"`
	DataHex                 string `json:"data_hex,omitempty"`
}

type EthereumSignedTx struct {
	RawTxHex string `json:"raw_tx_hex"`
	TxHash   string `json:"tx_hash"`
	From     string `json:"from"`
	ChainID  int64  `json:"chain_id"`
}

func (p EthereumUnsignedTx) Validate() error {
	if !common.IsHexAddress(p.From) {
		return errors.New("invalid from address")
	}
	if !common.IsHexAddress(p.To) {
		return errors.New("invalid to address")
	}
	if p.ChainID <= 0 {
		return errors.New("invalid chain_id")
	}
	if p.GasLimit == 0 {
		return errors.New("gas_limit must be > 0")
	}
	if _, err := parseWei(p.ValueWei); err != nil {
		return fmt.Errorf("value_wei: %w", err)
	}
	if _, err := parseWei(p.MaxFeePerGasWei); err != nil {
		return fmt.Errorf("max_fee_per_gas_wei: %w", err)
	}
	if _, err := parseWei(p.MaxPriorityFeePerGasWei); err != nil {
		return fmt.Errorf("max_priority_fee_per_gas_wei: %w", err)
	}
	if _, err := parseHexData(p.DataHex); err != nil {
		return fmt.Errorf("data_hex: %w", err)
	}
	return nil
}

func BuildEthereumTx(p EthereumUnsignedTx) (*types.Transaction, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}

	value, _ := parseWei(p.ValueWei)
	maxFee, _ := parseWei(p.MaxFeePerGasWei)
	maxPriority, _ := parseWei(p.MaxPriorityFeePerGasWei)
	if maxFee.Cmp(maxPriority) < 0 {
		return nil, errors.New("max_fee_per_gas_wei must be >= max_priority_fee_per_gas_wei")
	}

	toAddr := common.HexToAddress(p.To)
	data, _ := parseHexData(p.DataHex)

	tx := types.NewTx(&types.DynamicFeeTx{
		ChainID:   big.NewInt(p.ChainID),
		Nonce:     p.Nonce,
		GasTipCap: maxPriority,
		GasFeeCap: maxFee,
		Gas:       p.GasLimit,
		To:        &toAddr,
		Value:     value,
		Data:      data,
	})
	return tx, nil
}

func SignEthereumTx(p EthereumUnsignedTx, privKey *ecdsa.PrivateKey) (EthereumSignedTx, error) {
	tx, err := BuildEthereumTx(p)
	if err != nil {
		return EthereumSignedTx{}, err
	}

	chainID := big.NewInt(p.ChainID)
	signer := types.NewLondonSigner(chainID)
	signedTx, err := types.SignTx(tx, signer, privKey)
	if err != nil {
		return EthereumSignedTx{}, err
	}

	raw, err := signedTx.MarshalBinary()
	if err != nil {
		return EthereumSignedTx{}, err
	}

	from, err := types.Sender(signer, signedTx)
	if err != nil {
		return EthereumSignedTx{}, err
	}

	return EthereumSignedTx{
		RawTxHex: hexutil.Encode(raw),
		TxHash:   signedTx.Hash().Hex(),
		From:     from.Hex(),
		ChainID:  p.ChainID,
	}, nil
}

func VerifyEthereumSignedTx(unsigned EthereumUnsignedTx, signed EthereumSignedTx) (common.Address, error) {
	if err := unsigned.Validate(); err != nil {
		return common.Address{}, err
	}
	if signed.RawTxHex == "" {
		return common.Address{}, errors.New("raw_tx_hex is required")
	}
	if signed.ChainID <= 0 {
		return common.Address{}, errors.New("invalid signed chain_id")
	}

	rawBytes, err := hexutil.Decode(signed.RawTxHex)
	if err != nil {
		return common.Address{}, err
	}

	var tx types.Transaction
	if err := tx.UnmarshalBinary(rawBytes); err != nil {
		return common.Address{}, err
	}

	chainID := big.NewInt(unsigned.ChainID)
	signer := types.NewLondonSigner(chainID)
	from, err := types.Sender(signer, &tx)
	if err != nil {
		return common.Address{}, err
	}

	if signed.ChainID != unsigned.ChainID {
		return common.Address{}, errors.New("chain_id mismatch")
	}
	to := tx.To()
	if to == nil {
		return common.Address{}, errors.New("missing to address")
	}
	if common.HexToAddress(unsigned.To) != *to {
		return common.Address{}, errors.New("to address mismatch")
	}
	if tx.Nonce() != unsigned.Nonce {
		return common.Address{}, errors.New("nonce mismatch")
	}
	if tx.Gas() != unsigned.GasLimit {
		return common.Address{}, errors.New("gas_limit mismatch")
	}

	value, _ := parseWei(unsigned.ValueWei)
	if tx.Value().Cmp(value) != 0 {
		return common.Address{}, errors.New("value mismatch")
	}

	maxFee, _ := parseWei(unsigned.MaxFeePerGasWei)
	maxPriority, _ := parseWei(unsigned.MaxPriorityFeePerGasWei)
	if tx.GasFeeCap().Cmp(maxFee) != 0 {
		return common.Address{}, errors.New("max_fee_per_gas mismatch")
	}
	if tx.GasTipCap().Cmp(maxPriority) != 0 {
		return common.Address{}, errors.New("max_priority_fee_per_gas mismatch")
	}

	data, _ := parseHexData(unsigned.DataHex)
	if string(tx.Data()) != string(data) {
		return common.Address{}, errors.New("data mismatch")
	}

	if signed.TxHash != "" && signed.TxHash != tx.Hash().Hex() {
		return common.Address{}, errors.New("tx_hash mismatch")
	}

	if unsigned.From != "" && common.HexToAddress(unsigned.From) != from {
		return common.Address{}, errors.New("from address mismatch")
	}

	return from, nil
}

func parseWei(value string) (*big.Int, error) {
	if value == "" {
		return nil, errors.New("value is required")
	}
	parsed, ok := new(big.Int).SetString(value, 10)
	if !ok {
		return nil, errors.New("invalid wei value")
	}
	if parsed.Sign() < 0 {
		return nil, errors.New("value must be >= 0")
	}
	return parsed, nil
}

func parseHexData(dataHex string) ([]byte, error) {
	if dataHex == "" {
		return nil, nil
	}
	return hexutil.Decode(dataHex)
}
