# Wallet Service (In-Memory Demo)

Simple wallet service in Go with:
- ETH address as `wallet_id`
- signature-based transfer auth
- in-memory storage only

## Run

```bash
go run ./cmd/server
```

Default port: `8080` (or set `PORT` env).

## Test

```bash
go test ./...
```

## API

### 1) Create Wallet

- `POST /wallets`
-  Request Body: none

Response example:

```json
{
  "wallet_id": "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
  "balance": 0,
  "nonce": 0,
  "public_key": "048318535b54105d4a7aae60c08fc45f9687181b4fdfc625bd1a753fa7397fed753547f11ca8696646f2f3acb08e31016afac23e630c5d11f59f61fef57b0d2aa5",
  "private_key": "ac0974bec39a17e36ba4a6b4d238ff944bacb478cbed5efcae784d7bf4f2ff80"
}
```

Note: returning private key is for demo/testing only.

### 2) Get Wallet

- `GET /wallets/{wallet_id}`

Response example:

```json
{
  "wallet_id": "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
  "balance": 750,
  "nonce": 1
}
```

### 3) Transfer Funds (signature required)

- `POST /wallets/transfer`

Request body:

```json
{
  "source_wallet_id": "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
  "destination_wallet_id": "0x70997970C51812dc3A010C7d01b50e0d17dc79C8",
  "amount": 250,
  "nonce": 1,
  "signature": "0x7c49b30dcbe91990cebda871583d09b07e56fb8e09aee1d56f0d86163532601922a48e1d597a718defe8ce7472a070f43de4a5c3f5e9e09a149295dccdda1a3b1b"
}
```

Server sign payload format:

```text
lower(source_wallet_id)|lower(destination_wallet_id)|amount|nonce
```

Hash algorithm: `keccak256(payloadBytes)`.

Response example:

```json
{
  "source_wallet_id": "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
  "destination_wallet_id": "0x70997970C51812dc3A010C7d01b50e0d17dc79C8",
  "amount": 250,
  "source_balance": 750,
  "destination_balance": 250,
  "source_nonce": 1
}
```

### 4) Test-Only Faucet (for transfer testing)

- `POST /test/wallets/faucet`

Request body:

```json
{
  "wallet_id": "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
  "amount": 1000
}
```

Response example:

```json
{
  "wallet_id": "0xf39Fd6e51aad88F6F4ce6aB8827279cffFb92266",
  "balance": 1000,
  "nonce": 0
}
```

## Quick Manual Flow

1. Create source wallet and destination wallet (`POST /wallets` twice).
2. Fund source wallet via faucet (`POST /test/wallets/faucet`).
3. Sign transfer payload with source private key.
4. Call `POST /wallets/transfer`.
5. Query both wallets via `GET /wallets/{wallet_id}`.
