# Shopee Affiliate API — Authentication

## Authorization Header Format

```
Authorization: SHA256 Credential={AppId}, Timestamp={Timestamp}, Signature={Signature}
```

## Signature Calculation

```
signature = SHA256(AppId + Timestamp + Payload + Secret)
```

- **Payload**: the raw JSON request body string (e.g. `{"query":"..."}`)
- **Timestamp**: Unix epoch seconds (must be within 10 minutes of server time)
- **Signature**: 64-char lowercase hex

## Example

- AppId=`123456`, Secret=`demo`, Timestamp=`1577836800`
- Payload: `{"query":"{\nbrandOffer{\n    nodes{\n        commissionRate\n        offerName\n    }\n}\n}"}`
- Factor: `123456` + `1577836800` + `{payload}` + `demo`
- Signature: `dc88d72feea70c80c52c3399751a7d34966763f51a7f056aa070a5e9df645412`

## Notes

- Credentials (AppId, Secret) come from the affiliate platform dashboard.
- Escape inner double quotes in GraphQL string arguments within the JSON payload.
- The API uses GraphQL; all requests are POST with a JSON body containing a `query` field.
