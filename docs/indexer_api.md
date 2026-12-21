# TrusTrove Indexer API & Contract Provenance Documentation

## Overview
Public event responses include strict contract provenance fields:
- `network_passphrase`: Stellar network passphrase where the contract emitted the event.
- `contract_id`: Soroban contract ID (strkey starting with C...) emitting the event.
- `ledger`: Ledger sequence number.
- `transaction_hash`: Transaction hash in hex format.
- `event_id`: Unique stable event identifier.

All endpoints follow standard OpenAPI specifications and require proper parameter formatting as defined in `docs/openapi/indexer.yaml`.
