package main

import (
	"crypto/ecdsa"
	"encoding/base64"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"

	"github.com/mervey/wallet-system/internal/airgap"
	"github.com/mervey/wallet-system/internal/wallet/hd"
)

const chainEthereum = "ethereum"

func main() {
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(2)
	}

	var err error
	switch os.Args[1] {
	case "build-eth":
		err = runBuildEth(os.Args[2:])
	case "sign-eth":
		err = runSignEth(os.Args[2:])
	case "verify-eth":
		err = runVerifyEth(os.Args[2:])
	case "-h", "--help", "help":
		printUsage()
		return
	default:
		printUsage()
		os.Exit(2)
	}

	if err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func printUsage() {
	fmt.Println("airgap-cli <command> [options]")
	fmt.Println()
	fmt.Println("Commands:")
	fmt.Println("  build-eth    Build unsigned Ethereum envelope")
	fmt.Println("  sign-eth     Sign unsigned Ethereum envelope")
	fmt.Println("  verify-eth   Verify signed Ethereum envelope")
}

func runBuildEth(args []string) error {
	fs := flag.NewFlagSet("build-eth", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var (
		from       = fs.String("from", "", "from address (0x...)")
		to         = fs.String("to", "", "to address (0x...)")
		valueWei   = fs.String("value-wei", "", "value in wei")
		nonce      = fs.Uint64("nonce", 0, "nonce")
		gasLimit   = fs.Uint64("gas-limit", 0, "gas limit")
		maxFeeWei  = fs.String("max-fee-wei", "", "max fee per gas in wei")
		maxTipWei  = fs.String("max-tip-wei", "", "max priority fee per gas in wei")
		chainID    = fs.Int64("chain-id", 1, "chain id")
		dataHex    = fs.String("data-hex", "", "hex data (0x...)")
		note       = fs.String("note", "", "optional note")
		outPath    = fs.String("out", "", "output file")
		base64Out  = fs.Bool("base64", false, "output base64 string")
		prettyJSON = fs.Bool("pretty", false, "pretty JSON output")
	)

	if err := fs.Parse(args); err != nil {
		return err
	}

	unsigned := airgap.EthereumUnsignedTx{
		From:                    *from,
		To:                      *to,
		ValueWei:                *valueWei,
		Nonce:                   *nonce,
		GasLimit:                *gasLimit,
		MaxFeePerGasWei:         *maxFeeWei,
		MaxPriorityFeePerGasWei: *maxTipWei,
		ChainID:                 *chainID,
		DataHex:                 *dataHex,
	}

	if err := unsigned.Validate(); err != nil {
		return err
	}

	env, err := airgap.NewEnvelope(chainEthereum, airgap.EnvelopeUnsignedTx, unsigned, *note)
	if err != nil {
		return err
	}

	return writeEnvelope(env, *outPath, *base64Out, *prettyJSON)
}

func runSignEth(args []string) error {
	fs := flag.NewFlagSet("sign-eth", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var (
		inPath     = fs.String("in", "", "input file (envelope JSON)")
		payload    = fs.String("payload", "", "input payload string (json or base64)")
		base64In   = fs.Bool("base64", false, "input is base64")
		note       = fs.String("note", "", "optional note")
		outPath    = fs.String("out", "", "output file")
		base64Out  = fs.Bool("base64-out", false, "output base64 string")
		prettyJSON = fs.Bool("pretty", false, "pretty JSON output")

		mnemonic = fs.String("mnemonic", "", "BIP39 mnemonic")
		path     = fs.String("path", "m/44'/60'/0'/0/0", "derivation path")
		keystore = fs.String("keystore", "", "keystore file path")
		password = fs.String("password", "", "keystore password")
	)

	if err := fs.Parse(args); err != nil {
		return err
	}

	input, err := readInput(*inPath, *payload)
	if err != nil {
		return err
	}
	env, err := parseEnvelopeInput(input, *base64In)
	if err != nil {
		return err
	}
	if err := env.Verify(); err != nil {
		return err
	}
	if env.Type != airgap.EnvelopeUnsignedTx {
		return errors.New("input envelope must be unsigned_tx")
	}
	if env.Chain != chainEthereum {
		return errors.New("unsupported chain")
	}

	var unsigned airgap.EthereumUnsignedTx
	if err := json.Unmarshal(env.Payload, &unsigned); err != nil {
		return err
	}

	privKey, err := derivePrivateKey(*mnemonic, *path, *keystore, *password)
	if err != nil {
		return err
	}
	defer zeroECDSAKey(privKey)

	if err := ensureSignerMatches(unsigned.From, privKey); err != nil {
		return err
	}

	signedTx, err := airgap.SignEthereumTx(unsigned, privKey)
	if err != nil {
		return err
	}

	signedEnv, err := airgap.NewEnvelope(chainEthereum, airgap.EnvelopeSignedTx, signedTx, *note)
	if err != nil {
		return err
	}

	return writeEnvelope(signedEnv, *outPath, *base64Out, *prettyJSON)
}

func runVerifyEth(args []string) error {
	fs := flag.NewFlagSet("verify-eth", flag.ContinueOnError)
	fs.SetOutput(os.Stderr)

	var (
		unsignedPath    = fs.String("unsigned", "", "unsigned envelope file")
		signedPath      = fs.String("signed", "", "signed envelope file")
		unsignedPayload = fs.String("unsigned-payload", "", "unsigned envelope string")
		signedPayload   = fs.String("signed-payload", "", "signed envelope string")
		base64In        = fs.Bool("base64", false, "inputs are base64")
	)

	if err := fs.Parse(args); err != nil {
		return err
	}

	unsignedInput, err := readInput(*unsignedPath, *unsignedPayload)
	if err != nil {
		return err
	}
	signedInput, err := readInput(*signedPath, *signedPayload)
	if err != nil {
		return err
	}

	unsignedEnv, err := parseEnvelopeInput(unsignedInput, *base64In)
	if err != nil {
		return err
	}
	signedEnv, err := parseEnvelopeInput(signedInput, *base64In)
	if err != nil {
		return err
	}
	if err := unsignedEnv.Verify(); err != nil {
		return fmt.Errorf("unsigned envelope: %w", err)
	}
	if err := signedEnv.Verify(); err != nil {
		return fmt.Errorf("signed envelope: %w", err)
	}
	if unsignedEnv.Type != airgap.EnvelopeUnsignedTx {
		return errors.New("unsigned envelope type mismatch")
	}
	if signedEnv.Type != airgap.EnvelopeSignedTx {
		return errors.New("signed envelope type mismatch")
	}
	if unsignedEnv.Chain != chainEthereum || signedEnv.Chain != chainEthereum {
		return errors.New("unsupported chain")
	}

	var unsigned airgap.EthereumUnsignedTx
	if err := json.Unmarshal(unsignedEnv.Payload, &unsigned); err != nil {
		return err
	}
	var signed airgap.EthereumSignedTx
	if err := json.Unmarshal(signedEnv.Payload, &signed); err != nil {
		return err
	}

	from, err := airgap.VerifyEthereumSignedTx(unsigned, signed)
	if err != nil {
		return err
	}

	fmt.Printf("OK: signer=%s tx_hash=%s\n", from.Hex(), signed.TxHash)
	return nil
}

func parseEnvelopeInput(input []byte, base64Input bool) (airgap.Envelope, error) {
	if base64Input {
		decoded, err := base64.StdEncoding.DecodeString(strings.TrimSpace(string(input)))
		if err != nil {
			return airgap.Envelope{}, err
		}
		input = decoded
	}
	return airgap.ParseEnvelope(input)
}

func readInput(path, inline string) ([]byte, error) {
	switch {
	case path != "":
		return os.ReadFile(path)
	case inline != "":
		return []byte(inline), nil
	default:
		return nil, errors.New("missing input")
	}
}

func writeEnvelope(env airgap.Envelope, outPath string, base64Out bool, prettyJSON bool) error {
	var data []byte
	var err error
	if prettyJSON {
		data, err = json.MarshalIndent(env, "", "  ")
	} else {
		data, err = json.Marshal(env)
	}
	if err != nil {
		return err
	}

	if base64Out {
		data = []byte(base64.StdEncoding.EncodeToString(data))
	}

	if outPath == "" {
		_, err = os.Stdout.Write(append(data, '\n'))
		return err
	}
	return os.WriteFile(outPath, data, 0600)
}

func derivePrivateKey(mnemonic, path, keystore, password string) (*ecdsa.PrivateKey, error) {
	switch {
	case mnemonic != "":
		return deriveFromMnemonic(mnemonic, path)
	case keystore != "":
		return deriveFromKeystore(keystore, password, path)
	default:
		return nil, errors.New("provide --mnemonic or --keystore")
	}
}

func deriveFromMnemonic(mnemonic, path string) (*ecdsa.PrivateKey, error) {
	seed, err := hd.MnemonicToSeed(mnemonic, "")
	if err != nil {
		return nil, err
	}
	masterKey, err := hd.NewMasterKey(seed)
	if err != nil {
		return nil, err
	}
	childKey, err := masterKey.DerivePath(path)
	if err != nil {
		return nil, err
	}
	return crypto.ToECDSA(childKey.PrivateKey())
}

func deriveFromKeystore(path, password, derivationPath string) (*ecdsa.PrivateKey, error) {
	ks := hd.NewKeystore(path)
	if err := ks.Unlock(password); err != nil {
		return nil, err
	}
	defer ks.Lock()

	childKey, err := ks.DeriveKey(derivationPath)
	if err != nil {
		return nil, err
	}
	return crypto.ToECDSA(childKey.PrivateKey())
}

func ensureSignerMatches(expected string, privKey *ecdsa.PrivateKey) error {
	if expected == "" {
		return nil
	}
	derived := crypto.PubkeyToAddress(privKey.PublicKey)
	if common.HexToAddress(expected) != derived {
		return errors.New("derived signer does not match from address")
	}
	return nil
}

func zeroECDSAKey(key *ecdsa.PrivateKey) {
	if key == nil || key.D == nil {
		return
	}
	key.D.SetInt64(0)
}
