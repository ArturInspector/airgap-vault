package airgap

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"

	"github.com/google/uuid"
)

const EnvelopeVersion = "1"

type EnvelopeType string

const (
	EnvelopeUnsignedTx EnvelopeType = "unsigned_tx"
	EnvelopeSignedTx   EnvelopeType = "signed_tx"
)

type Envelope struct {
	Version     string          `json:"version"`
	ID          string          `json:"id"`
	Type        EnvelopeType    `json:"type"`
	Chain       string          `json:"chain"`
	CreatedAt   string          `json:"created_at"`
	Payload     json.RawMessage `json:"payload"`
	PayloadHash string          `json:"payload_hash"`
	Note        string          `json:"note,omitempty"`
}

func NewEnvelope(chain string, envType EnvelopeType, payload any, note string) (Envelope, error) {
	if chain == "" {
		return Envelope{}, errors.New("chain is required")
	}
	if envType == "" {
		return Envelope{}, errors.New("envelope type is required")
	}

	payloadBytes, err := json.Marshal(payload)
	if err != nil {
		return Envelope{}, err
	}

	hash := sha256.Sum256(payloadBytes)

	return Envelope{
		Version:     EnvelopeVersion,
		ID:          uuid.NewString(),
		Type:        envType,
		Chain:       chain,
		CreatedAt:   time.Now().UTC().Format(time.RFC3339Nano),
		Payload:     payloadBytes,
		PayloadHash: hex.EncodeToString(hash[:]),
		Note:        note,
	}, nil
}

func ParseEnvelope(data []byte) (Envelope, error) {
	var env Envelope
	if err := json.Unmarshal(data, &env); err != nil {
		return Envelope{}, err
	}
	return env, nil
}

func (e Envelope) Verify() error {
	if e.Version != EnvelopeVersion {
		return errors.New("unsupported envelope version")
	}
	if e.ID == "" {
		return errors.New("missing envelope id")
	}
	if e.Type == "" {
		return errors.New("missing envelope type")
	}
	if e.Chain == "" {
		return errors.New("missing chain")
	}
	if e.CreatedAt == "" {
		return errors.New("missing created_at")
	}
	if _, err := time.Parse(time.RFC3339Nano, e.CreatedAt); err != nil {
		return errors.New("invalid created_at")
	}
	if len(e.Payload) == 0 {
		return errors.New("missing payload")
	}
	if e.PayloadHash == "" {
		return errors.New("missing payload_hash")
	}

	canonicalPayload, err := canonicalizePayload(e.Payload)
	if err != nil {
		return err
	}
	hash := sha256.Sum256(canonicalPayload)
	if hex.EncodeToString(hash[:]) != e.PayloadHash {
		return errors.New("payload_hash mismatch")
	}
	return nil
}

func canonicalizePayload(payload json.RawMessage) ([]byte, error) {
	var payloadObj any
	if err := json.Unmarshal(payload, &payloadObj); err != nil {
		return nil, err
	}
	return json.Marshal(payloadObj)
}
