package shopee

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"sort"
	"strconv"
	"time"
)

const apiURL = "https://open-api.affiliate.shopee.com.br/graphql"

type Client struct {
	appID  string
	secret string
	http   *http.Client
}

func NewClient(appID, secret string) *Client {
	return &Client{appID: appID, secret: secret, http: &http.Client{Timeout: 15 * time.Second}}
}

// --- Types ---

type PageInfo struct {
	Page        int    `json:"page"`
	Limit       int    `json:"limit"`
	HasNextPage bool   `json:"hasNextPage"`
	ScrollID    string `json:"scrollId"`
}

type ProductOffer struct {
	ItemID            int64   `json:"itemId"`
	CommissionRate    string  `json:"commissionRate"`
	Price             float64 `json:"price"`
	PriceMin          float64 `json:"priceMin"`
	PriceMax          float64 `json:"priceMax"`
	Sales             int     `json:"sales"`
	ImageURL          string  `json:"imageUrl"`
	ProductName       string  `json:"productName"`
	ShopName          string  `json:"shopName"`
	ProductLink       string  `json:"productLink"`
	OfferLink         string  `json:"offerLink"`
	PeriodStartTime   int64   `json:"periodStartTime"`
	PeriodEndTime     int64   `json:"periodEndTime"`
	RatingStar        float64 `json:"ratingStar"`
	PriceDiscountRate string  `json:"priceDiscountRate"`
	ShopID            int64   `json:"shopId"`
	ShopType          int     `json:"shopType"`
}

type ShopOffer struct {
	CommissionRate      string  `json:"commissionRate"`
	ImageURL            string  `json:"imageUrl"`
	OfferLink           string  `json:"offerLink"`
	OriginalLink        string  `json:"originalLink"`
	ShopID              int64   `json:"shopId"`
	ShopName            string  `json:"shopName"`
	PeriodStartTime     int64   `json:"periodStartTime"`
	PeriodEndTime       int64   `json:"periodEndTime"`
	RatingStar          float64 `json:"ratingStar"`
	ShopType            int     `json:"shopType"`
	RemainingBudget     float64 `json:"remainingBudget"`
	SellerCommCoveRatio string  `json:"sellerCommCoveRatio"`
}

type ShopeeOffer struct {
	CommissionRate  string `json:"commissionRate"`
	ImageURL        string `json:"imageUrl"`
	OfferLink       string `json:"offerLink"`
	OriginalLink    string `json:"originalLink"`
	OfferName       string `json:"offerName"`
	OfferType       int    `json:"offerType"`
	CategoryID      int64  `json:"categoryId"`
	CollectionID    int64  `json:"collectionId"`
	PeriodStartTime int64  `json:"periodStartTime"`
	PeriodEndTime   int64  `json:"periodEndTime"`
}

type ShortLink struct {
	ShortLink string `json:"shortLink"`
	LongLink  string `json:"longLink"`
}

// --- Methods ---

func (c *Client) ProductOffers(keyword string, page, limit int) ([]ProductOffer, PageInfo, error) {
	query := fmt.Sprintf(`{
		productOfferV2(keyword: %q, sortType: 2, page: %d, limit: %d) {
			nodes {
				itemId commissionRate price priceMin priceMax sales
				imageUrl productName shopName productLink offerLink
				periodStartTime periodEndTime ratingStar priceDiscountRate
				shopId shopType
			}
			pageInfo { page limit hasNextPage scrollId }
		}
	}`, keyword, page, limit)

	var out struct {
		ProductOfferV2 struct {
			Nodes    []ProductOffer `json:"nodes"`
			PageInfo PageInfo       `json:"pageInfo"`
		} `json:"productOfferV2"`
	}
	if err := c.do(query, &out); err != nil {

		return nil, PageInfo{}, err
	}

	// Secondary sort: rating desc, tertiary: price asc
	nodes := out.ProductOfferV2.Nodes
	sort.Slice(nodes, func(i, j int) bool {
		if nodes[i].RatingStar != nodes[j].RatingStar {
			return nodes[i].RatingStar > nodes[j].RatingStar
		}
		return nodes[i].Price < nodes[j].Price
	})

	return nodes, out.ProductOfferV2.PageInfo, nil
}

func (c *Client) ShopOffers(keyword string, page, limit int) ([]ShopOffer, PageInfo, error) {
	query := fmt.Sprintf(`{
		shopOfferV2(keyword: %q, page: %d, limit: %d) {
			nodes {
				commissionRate imageUrl offerLink originalLink shopId shopName
				periodStartTime periodEndTime ratingStar shopType
				remainingBudget sellerCommCoveRatio
			}
			pageInfo { page limit hasNextPage scrollId }
		}
	}`, keyword, page, limit)

	var out struct {
		ShopOfferV2 struct {
			Nodes    []ShopOffer `json:"nodes"`
			PageInfo PageInfo    `json:"pageInfo"`
		} `json:"shopOfferV2"`
	}
	if err := c.do(query, &out); err != nil {
		return nil, PageInfo{}, err
	}
	return out.ShopOfferV2.Nodes, out.ShopOfferV2.PageInfo, nil
}

func (c *Client) ShopeeOffers(keyword string, page, limit int) ([]ShopeeOffer, PageInfo, error) {
	query := fmt.Sprintf(`{
		shopeeOfferV2(keyword: %q, page: %d, limit: %d) {
			nodes {
				commissionRate imageUrl offerLink originalLink offerName
				offerType categoryId collectionId periodStartTime periodEndTime
			}
			pageInfo { page limit hasNextPage scrollId }
		}
	}`, keyword, page, limit)

	var out struct {
		ShopeeOfferV2 struct {
			Nodes    []ShopeeOffer `json:"nodes"`
			PageInfo PageInfo      `json:"pageInfo"`
		} `json:"shopeeOfferV2"`
	}
	if err := c.do(query, &out); err != nil {
		return nil, PageInfo{}, err
	}
	return out.ShopeeOfferV2.Nodes, out.ShopeeOfferV2.PageInfo, nil
}

func (c *Client) GenerateShortLink(originURL string, subIDs []string) (ShortLink, error) {
	if subIDs == nil {
		subIDs = []string{}
	}
	subIDsJSON, _ := json.Marshal(subIDs)
	query := fmt.Sprintf(`mutation {
		generateShortLink(input: { originUrl: %q, subIds: %s }) {
			shortLink longLink
		}
	}`, originURL, subIDsJSON)

	var out struct {
		GenerateShortLink ShortLink `json:"generateShortLink"`
	}
	if err := c.do(query, &out); err != nil {
		return ShortLink{}, err
	}
	return out.GenerateShortLink, nil
}

// --- Transport ---

func (c *Client) do(query string, dest any) error {
	payload, _ := json.Marshal(map[string]string{"query": query})

	timestamp := strconv.FormatInt(time.Now().UTC().Unix(), 10)
	sig := fmt.Sprintf("%x", sha256.Sum256([]byte(c.appID+timestamp+string(payload)+c.secret)))
	auth := fmt.Sprintf("SHA256 Credential=%s, Timestamp=%s, Signature=%s", c.appID, timestamp, sig)

	req, err := http.NewRequest(http.MethodPost, apiURL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", auth)

	resp, err := c.http.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	var result struct {
		Data   json.RawMessage `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	if err := json.Unmarshal(body, &result); err != nil {
		return err
	}
	if len(result.Errors) > 0 {
		return fmt.Errorf("graphql error: %s", result.Errors[0].Message)
	}
	return json.Unmarshal(result.Data, dest)
}
