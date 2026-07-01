package shopee_api

import (
	"log/slog"
	"net/http"
	"strconv"

	"shopee-api/internal/shopee"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	client *shopee.Client
}

func NewHandler(client *shopee.Client) *Handler {
	return &Handler{client: client}
}

func (h *Handler) ProductOffers(c *gin.Context) {
	keyword := c.Query("keyword")
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "50"))

	nodes, pageInfo, err := h.client.ProductOffers(keyword, page, limit)
	if err != nil {
		slog.Error("ProductOffers", "err", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"nodes": nodes, "pageInfo": pageInfo})
}

func (h *Handler) GenerateShortLink(c *gin.Context) {
	var body struct {
		OriginURL string   `json:"originUrl" binding:"required"`
		SubIDs    []string `json:"subIds"`
	}
	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	link, err := h.client.GenerateShortLink(body.OriginURL, body.SubIDs)
	if err != nil {
		slog.Error("GenerateShortLink", "err", err)
		c.JSON(http.StatusBadGateway, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, link)
}
