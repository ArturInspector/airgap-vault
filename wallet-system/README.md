# Wallet System

Production-grade cryptocurrency custodial wallet system with air-gapped architecture for exchanges and payment processors.

## Architecture Overview

```mermaid
graph TB
    subgraph "Online Zone"
        HW[Hot Wallet<br/>Transaction Builder]
        ORCH[Orchestrator<br/>Business Logic]
        DB[(PostgreSQL<br/>Ledger)]
    end
    
    subgraph "Air-Gap Transport"
        USB[USB Drive / QR Code]
    end
    
    subgraph "Offline Zone"
        CS[Cold Signer<br/>Master Seed + HSM]
    end
    
    USER[User Request] --> ORCH
    HW <--> |gRPC/TLS| ORCH
    ORCH <--> DB
    ORCH -.->|Unsigned TX| USB
    USB -.->|Signed TX| ORCH
    USB <--> CS
    HW -->|Broadcast| BLOCKCHAIN[Blockchain Network]
    
    style CS fill:#90EE90
    style HW fill:#FFB6C1
    style ORCH fill:#87CEEB
    style USB fill:#FFD700
```

## Key Features

**Zero-Trust Architecture**
- Hot wallet holds ZERO private keys
- Cold signer never connects to internet
- Physical air-gap between online and signing components

**Multi-Chain Support**
- Ethereum (EVM-compatible chains)
- Bitcoin (UTXO-based chains)
- Extensible architecture for additional chains

**Enterprise-Grade Security**
- BIP32/39/44 HD wallet implementation
- Double-entry accounting ledger
- Configurable withdrawal limits and policies
- Rate limiting and TLS mutual authentication

**Operational Excellence**
- Automatic UTXO consolidation
- Nonce management for Ethereum
- Address pool pre-generation
- Graceful shutdown and error recovery

## Production Plan

See [docs/production-plan.md](docs/production-plan.md) for a realistic path to deploy and who this is for.

## Airgap Tools (MVP)

- **airgap-cli**: build unsigned envelopes, sign offline, verify signed payloads.
- **airgap-ui**: local web UI to render QR and decode base64 envelopes.

## Transaction Flow

```mermaid
sequenceDiagram
    participant User
    participant Orchestrator
    participant HotWallet
    participant ColdSigner
    participant Blockchain
    
    User->>Orchestrator: Request Withdrawal
    Orchestrator->>Orchestrator: Validate Limits & Balance
    Orchestrator->>HotWallet: Build Unsigned TX
    HotWallet->>HotWallet: Fetch Nonce & Gas Price
    HotWallet-->>Orchestrator: Unsigned TX
    
    Note over Orchestrator,ColdSigner: Air-Gap Transfer (USB/QR)
    
    Orchestrator->>ColdSigner: Transfer Unsigned TX
    ColdSigner->>ColdSigner: Verify & Sign with Private Key
    ColdSigner-->>Orchestrator: Signed TX
    
    Orchestrator->>HotWallet: Broadcast Signed TX
    HotWallet->>Blockchain: Send Transaction
    Blockchain-->>HotWallet: TX Hash
    HotWallet-->>User: Confirmation
    
    Orchestrator->>Orchestrator: Record in Ledger
```

## Component Responsibilities

```mermaid
flowchart LR
    subgraph Hot["Hot Wallet (Online)"]
        H1[Monitor Deposits]
        H2[Build Unsigned TX]
        H3[Broadcast Signed TX]
        H4[Manage Address Pool]
    end
    
    subgraph Cold["Cold Signer (Offline)"]
        C1[Store Master Seed]
        C2[Derive Keys BIP44]
        C3[Sign Transactions]
        C4[Verify TX Data]
    end
    
    subgraph Orch["Orchestrator (Online)"]
        O1[Enforce Policies]
        O2[Ledger Accounting]
        O3[Coordinate Services]
        O4[Withdrawal Limits]
    end
    
    style Hot fill:#FFE4E1
    style Cold fill:#E0FFE0
    style Orch fill:#E0F0FF
```

## Quick Start

### Prerequisites

```bash
go 1.21+
postgresql 15+
ethereum node (geth/infura)
```

### Installation

```bash
git clone <repository-url>
cd wallet-system
make deps
make build
```

### Configuration

```bash
cp config.example.json config.json
# Edit config.json with your settings
```

### Running Services

```bash
# Terminal 1: Orchestrator
./bin/orchestrator -config config.json

# Terminal 2: Hot Wallet
./bin/hot-wallet -config config.json

# Cold Signer (on air-gapped machine)
./bin/cold-signer -config config.json
```

### Airgap CLI (local demo)

```bash
go build ./cmd/airgap-cli

./airgap-cli build-eth \
  --from 0x... \
  --to 0x... \
  --value-wei 1000000000000000000 \
  --nonce 1 \
  --gas-limit 21000 \
  --max-fee-wei 30000000000 \
  --max-tip-wei 1500000000 \
  --chain-id 1 \
  --out unsigned.json

./airgap-cli sign-eth \
  --in unsigned.json \
  --mnemonic "word1 word2 ..." \
  --out signed.json

./airgap-cli verify-eth --unsigned unsigned.json --signed signed.json
```

### Airgap UI

```bash
go build ./cmd/airgap-ui
./airgap-ui -listen 127.0.0.1:8082
```

## Project Structure

```
wallet-system/
├── cmd/                    # Service entrypoints
│   ├── hot-wallet/
│   ├── cold-signer/
│   └── orchestrator/
├── internal/              
│   ├── config/           # Configuration management
│   ├── wallet/           # HD wallet, BIP39/44
│   ├── txbuilder/        # Multi-chain TX builders
│   ├── ledger/           # Double-entry accounting
│   ├── signer/           # ECDSA signing
│   ├── transport/        # Air-gap communication
│   └── security/         # Policy enforcement
├── docs/                 # Documentation
│   ├── about.md         # Project philosophy
│   ├── problems/        # Problem domain analysis
│   ├── core/            # Core architecture docs
│   ├── math/            # Cryptographic primitives
│   └── formality/       # Formal specifications
└── scripts/             # Utilities
```

## API Examples

### Request Deposit Address

```bash
curl http://localhost:8080/address?chain=ethereum
```

### Build Transaction

```bash
curl -X POST http://localhost:8080/tx/build \
  -H "Content-Type: application/json" \
  -d '{
    "chain": "ethereum",
    "from": "0x...",
    "to": "0x...",
    "amount": "1.5"
  }'
```

### Broadcast Signed Transaction

```bash
curl -X POST http://localhost:8080/tx/broadcast \
  -H "Content-Type: application/json" \
  -d @signed_tx.json
```

## Security Model

```mermaid
graph TD
    A[Attacker Capabilities]
    
    A --> B[Compromise Hot Wallet]
    A --> C[MITM Network Traffic]
    A --> D[Database Access]
    A --> E[Social Engineering]
    
    B --> B1[No Private Keys Stored]
    C --> C1[TLS + Signature Verification]
    D --> D1[No Keys in Database]
    E --> E1[Manual Verification on Cold Signer]
    
    B1 --> F[Theft Requires Cold Signer Compromise]
    C1 --> F
    D1 --> F
    E1 --> F
    
    F --> G[Physical Access + HSM Bypass]
    
    style F fill:#90EE90
    style G fill:#FFB6C1
```

## Critical Considerations and Pitfalls

### 1. Nonce Management (Ethereum)

**Problem:** Ethereum requires sequential nonces per address. Concurrent transactions can cause nonce conflicts.

**Solution:**
```go
// Local nonce tracking prevents conflicts
nonceMap map[string]uint64

// Always use pending nonce + local counter
nonce = max(pending_nonce, local_nonce) + 1
```

**Pitfall:** If hot wallet crashes, nonce map is lost → must resync from chain.

### 2. UTXO Consolidation (Bitcoin)

**Problem:** Each deposit creates a new UTXO. Withdrawals with 100+ inputs = expensive TX fees.

**Solution:**
```go
// Periodic consolidation when UTXO count is high
if len(utxos) > 50 && fee_rate < threshold {
    consolidate_to_single_output()
}
```

**Pitfall:** Consolidation during high fee periods wastes money. Schedule during low-activity hours.

### 3. Air-Gap Transport Security

**Problem:** USB drive can be intercepted or infected with malware.

**Solution:**
- Sign transactions hash before transfer
- Verify signature on cold signer
- Use write-once media or hardware-based transport

**Pitfall:** Unsigned TX contain metadata (addresses, amounts) → privacy leak if intercepted.

### 4. Key Derivation Path Collisions

**Problem:** Multiple services deriving from same master seed can reuse addresses.

**Solution:**
```
Hot wallet:  m/44'/60'/0'/0/x
Cold storage: m/44'/60'/0'/1/x
Change addr:  m/44'/60'/0'/2/x
```

**Pitfall:** BIP44 specifies account level (`0'`), not service level. Document your derivation scheme.

### 5. Race Conditions in Address Pool

**Problem:** Two concurrent requests might assign the same deposit address.

**Solution:**
```go
// Atomic mark-as-used
UPDATE addresses 
SET is_used = true 
WHERE id = ? AND is_used = false
RETURNING *
```

**Pitfall:** If DB transaction fails after returning address to user, address is lost.

### 6. Signature Malleability

**Problem:** ECDSA signatures (r, s) have a malleable component. Attacker can flip `s` to `n-s` → different TX hash, same validity.

**Solution:**
```go
// Enforce low-s value (BIP62)
if s > curve.N / 2 {
    s = curve.N - s
}
```

**Pitfall:** Ethereum replay protection requires correct `v` value (chain ID dependent).

### 7. Gas Price Estimation

**Problem:** Gas price spikes during network congestion → transactions stuck in mempool.

**Solution:**
```go
// Multiple pricing strategies
switch priority {
case "fast":   gasPrice = oracle.fast() * 1.2
case "normal": gasPrice = oracle.standard()
case "slow":   gasPrice = oracle.safe_low()
}
```

**Pitfall:** EIP-1559 requires `maxFeePerGas` and `maxPriorityFee` → different TX structure.

### 8. HSM Integration

**Problem:** Cloud HSMs have API rate limits and latency. On-prem HSMs require PKCS#11 drivers.

**Solution:**
```go
// Batch signing reduces HSM calls
batch := collect_pending_tx(max=50)
signatures := hsm.SignBatch(batch)
```

**Pitfall:** HSM key backup/recovery is complex. Test disaster recovery procedures.

### 9. Withdrawal Limit Edge Cases

**Problem:** User withdraws exactly at limit → next withdrawal fails even if balance exists.

**Solution:**
```go
// Sliding window vs fixed window limits
daily_spent := sum_withdrawals(user, last_24h)
if amount + daily_spent > daily_limit {
    return ErrLimitExceeded
}
```

**Pitfall:** Time zone boundaries → user can double spend across midnight UTC.

### 10. Testnet vs Mainnet Configuration

**Problem:** Using mainnet RPC with testnet keys → real money loss.

**Solution:**
```go
// Chain ID validation
if tx.ChainID != cfg.ExpectedChainID {
    return ErrChainMismatch
}
```

**Pitfall:** Testnet addresses are valid mainnet addresses → no format check will catch this.

## Testing

```bash
# Unit tests
make test

# Integration tests (requires postgres + ethereum node)
make test-integration

# Generate test mnemonic
make gen-mnemonic
```

## Documentation

- [About](docs/about.md) - Project philosophy and goals
- [Architecture](docs/architecture.md) - System design overview
- [Problems](docs/problems/) - Security and scalability challenges
- [Core Concepts](docs/core/) - Transaction flow and components
- [Mathematics](docs/math/) - HD derivation and cryptography
- [Formal Specs](docs/formality/) - Type specifications and proofs

## Contributing

This is a reference implementation for educational and portfolio purposes.  
Production use requires additional hardening:

- [ ] HSM integration (YubiHSM, AWS CloudHSM)
- [ ] Rate limiting and DDoS protection
- [ ] Comprehensive audit logging
- [ ] Monitoring and alerting (Prometheus/Grafana)
- [ ] Automated backups and disaster recovery
- [ ] Third-party security audit

## License

MIT License - See LICENSE file for details.

## Acknowledgments

Built on principles from:
- Bitcoin Core (UTXO model, BIP standards)
- Ethereum Foundation (account model, EIP specifications)
- Lisp/Scheme (procedural composition philosophy)
- Formal methods (invariants, state machines)

---

**⚠️ Security Notice**

This is a proof-of-concept implementation. Do NOT use in production without:
1. Professional security audit
2. HSM integration
3. Comprehensive testing
4. Disaster recovery plan
5. Insurance coverage

**Crypto operations are irreversible. Test thoroughly on testnet first.**

