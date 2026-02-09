# Contract Scanner API

Smart contract risk scanner with x402 micropayments.

## Price
$0.01 USDC per scan

## API

### GET /
Service info

### GET /.well-known/x402
Payment configuration

### POST /api/scan
Scan a contract (requires x402 payment)

**Request:**
```json
{
  "address": "0x...",
  "chain": "base"
}
```

**Response:**
```json
{
  "data": {
    "address": "0x...",
    "chain": "base",
    "risk_score": 35,
    "is_verified": true,
    "is_proxy": false,
    "is_honeypot": false,
    "flags": [],
    "warnings": [],
    "scanned_at": 1739100000
  },
  "payment_verified": true
}
```

## Risk Scores
- 0-30: Low risk
- 31-60: Medium risk
- 61-100: High risk

## Deployment

```bash
docker build -t contract-scanner .
docker run -p 8080:8080 contract-scanner
```
