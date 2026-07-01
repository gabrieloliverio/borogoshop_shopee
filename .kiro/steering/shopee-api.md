# Shopee API

It's a GraphQL API, hence, all requests must be sent as POST.

See [auth.md](auth.md).

## Operations

### shopOfferV2

Used to retrieve offers for a given shop.

#### Parameters

| Parameter | Type | Required | Default | Description |
|---|---|---|---|---|
| `keyword` | `String` | optional | — | Search by shop name |
| `shopType` | `Int[]` | optional | — | Filter specific shop type: `0` = ALL, `1` = OFFICIAL_SHOP (mall), `2` = PREFERRED_SHOP (Star), `3` = CROSS_BORDER_SHOP |
| `sortType` | `Int` | optional | `1` | `1` = Sort by last update time, `2` = Sort by commission rate (high→low), `3` = Sort by popular shop (high→low) |
| `sellerCommCoveRatio` | `String` | optional | — | Minimum ratio of products with seller commission. e.g. `"0.0123"` for ≥ 1.23% |
| `page` | `Int` | optional | `1` | Page number |
| `limit` | `Int` | optional | `20` | Number of results per page |
| `shopId` | `Int64` | optional | — | Query by specific shop ID |
| `isKeySeller` | `Boolean` | optional | — | Filter by key seller status |

#### Response

```graphql
{
  shopOfferV2 {
    nodes {
      commissionRate
      imageUrl
      offerLink
      originalLink
      shopId
      shopName
      periodStartTime
      periodEndTime
      bannerInfo {
        count
        banners {
          fileName
          imageHeight
          imageWidth
          imageSize
          imageUrl
        }
      }
      ratingStar
      shopType
      remainingBudget
      sellerCommCoveRatio
    }
    pageInfo {
      page
      limit
      hasNextPage
      scrollId
    }
  }
}
```

### Shopee Offer

Used to fetch Shopee offers based on an (optional) search keyword.

#### Parameters

| Parameter | Type | Required | Default | Description |
|---|---|---|---|---|
| `keyword` | `String` | optional | — | Search by offer name |
| `sortType` | `Int` | optional | `1` | `1` = Sort by latest update time, `2` = Sort by commission rate (high→low) |
| `page` | `Int` | optional | `1` | Page number |
| `limit` | `Int` | optional | `20` | Number of results per page |

#### Response

```graphql
{
  shopeeOfferV2 {
    nodes {
      commissionRate
      imageUrl
      offerLink
      originalLink
      offerName
      offerType
      categoryId
      collectionId
      periodStartTime
      periodEndTime
    }
    pageInfo {
      page
      limit
      hasNextPage
      scrollId
    }
  }
}
```

### Product Offer

Used to fetch product offers based on a search keyword.

#### Parameters

| Parameter | Type | Required | Default | Description |
|---|---|---|---|---|
| `listType` | `Int` | optional | `0` | Type of product offer list: `0` = ALL, `1` = HIGHEST_COMMISSION, `2` = TOP_PERFORMING, `3` = LANDING_CATEGORY, `4` = DETAIL_CATEGORY, `5` = DETAIL_SHOP, `6` = DETAIL_COLLECTION |
| `matchId` | `Int64` | optional | — | CategoryId for `listType` = LANDING_CATEGORY or DETAIL_CATEGORY; ShopId for DETAIL_SHOP; CollectionId for DETAIL_COLLECTION |
| `keyword` | `String` | optional | — | Search by product name |
| `sortType` | `Int` | optional | — | `1` = Relevance (keyword search only), `2` = Sold count (high→low), `3` = Price (high→low), `4` = Price (low→high), `5` = Commission rate (high→low) |
| `page` | `Int` | optional | `1` | Page number |
| `limit` | `Int` | optional | `20` | Number of results per page |
| `itemId` | `Int64` | optional | — | Filter by item ID |
| `shopId` | `Int64` | optional | — | Filter by shop ID |
| `productCatId` | `Int` | optional | — | Filter by category ID |
| `isAMSOffer` | `Boolean` | optional | — | Filter AMS offers |
| `isKeySeller` | `Boolean` | optional | — | Filter by key seller status |

#### Response

```graphql
{
  productOfferV2(keyword: "secador cabelo") {
    nodes {
      itemId
      commissionRate
      appExistRate
      appNewRate
      webExistRate
      webNewRate
      commission
      price
      sales
      imageUrl
      productName
      shopName
      productLink
      offerLink
      periodEndTime
      periodStartTime
      priceMin
      priceMax
      productCatIds
      ratingStar
      priceDiscountRate
      shopId
      shopType
      sellerCommissionRate
      shopeeCommissionRate
    }
    pageInfo {
      page
      limit
      hasNextPage
      scrollId
    }
  }
}
```

### Mutation - generateShortLink

Mutation used to generate a short affiliate tracking link from a product URL.

#### Parameters

| Parameter | Type | Required | Description |
|---|---|---|---|
| `input` | `Object` | required | — |
| `input.originUrl` | `String` | required | Origin URL to shorten |
| `input.subIds` | `String[]` | optional | Sub IDs used in UTM content tracking link (up to 5 values) |

#### Mutation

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
