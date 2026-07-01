# generateShortLink

Mutation used to generate a short affiliate tracking link from a product URL.

## Parameters

| Parameter | Type | Required | Description |
|---|---|---|---|
| `input` | `Object` | required | — |
| `input.originUrl` | `String` | required | Origin URL to shorten |
| `input.subIds` | `String[]` | optional | Sub IDs used in UTM content tracking link (up to 5 values) |

## Response

```graphql
mutation {
  generateShortLink(input: { originUrl: "...", subIds: [] }) {
    shortLink
    longLink
  }
}
```

| Field | Type | Description |
|---|---|---|
| `shortLink` | `String` | Shortened affiliate link |
| `longLink` | `String` | Long tracking link (before shortening) |
