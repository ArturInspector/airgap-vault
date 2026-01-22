## Production plan (air-gap wallet system)

### Who integrates this
- Exchanges and brokers (custody + withdrawals)
- Payment processors (merchant payouts)
- Treasury ops for funds / DAOs
- Stablecoin issuers (reserve management)
- Enterprise treasuries (controlled crypto spend)

### Real, useful value
- Offline private keys; online stack never sees secrets.
- Human-verifiable signing step (reduce hot-wallet risk).
- Clear audit trail: who requested, who approved, who signed.
- Policy enforcement before signing (limits, whitelists).

### Air-gap transport options
- QR payloads (camera-based, no media contamination)
- USB with write-once media (for large payloads)
- NFC/one-time code (short payloads)
- Manual checksum + human verification (low-tech fallback)

### MVP that is actually usable
1. **Deterministic envelope format** for unsigned/signed TX.
2. **Offline signer** (CLI) that reads unsigned payload and outputs signed payload.
3. **Online builder** (CLI/API) that creates unsigned payload.
4. **Operator UI** to render QR and decode payloads.
5. **Basic policy checks** (amount, chain, address format).

### Hardening for production
- HSM integration (PKCS#11 or cloud HSM).
- Withdrawal approval workflow (multi-operator + time locks).
- Immutable audit log (WORM storage).
- Monitoring/alerting + incident runbooks.
- Disaster recovery: key backup and restore drills.

### Integration contract (boundary)
- Online systems generate unsigned envelope.
- Offline signer verifies, signs, returns signed envelope.
- Online systems broadcast and record results.

This repo now provides the envelope spec + CLI + UI to make the air-gap workflow real.
