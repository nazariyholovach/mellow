package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/nazariyholovach/mellow/apps/api/cfg/env"
)

func main() {
	cfg, err := env.Load()
	if err != nil {
		log.Fatal(err)
	}

	router := gin.Default()

	// Health check
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "ok",
		})
	})

	log.Printf("🚀 API running at http://localhost:%d", cfg.Port)

	if err := router.Run(fmt.Sprintf(":%d", cfg.Port)); err != nil {
		log.Fatal(err)
	}
}
