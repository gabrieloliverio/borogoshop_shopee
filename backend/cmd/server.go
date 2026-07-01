package main

import (
	"log/slog"
	"os"

	shopee_api "shopee-api"
	"shopee-api/internal/shopee"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func main() {
	appID := os.Getenv("APP_ID")
	secret := os.Getenv("SECRET")
	if appID == "" || secret == "" {
		slog.Error("APP_ID and SECRET must be set")
		os.Exit(1)
	}

	client := shopee.NewClient(appID, secret)
	h := shopee_api.NewHandler(client)

	r := gin.Default()
	r.Use(cors.Default())
	r.GET("/api/products", h.ProductOffers)
	r.POST("/api/short-link", h.GenerateShortLink)

	if err := r.Run("0.0.0.0:8080"); err != nil {
		slog.Error("server failed", "err", err)
		os.Exit(1)
	}
}
