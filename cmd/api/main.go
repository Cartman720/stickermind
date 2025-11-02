package main

import (
	"fmt"
	"log"
	"os"

	"github.com/gin-gonic/gin"
	"go.uber.org/zap"

	_ "github.com/cartman720/stickermind/docs"
	"github.com/cartman720/stickermind/internal/config"
	"github.com/cartman720/stickermind/internal/db"
	httpserver "github.com/cartman720/stickermind/internal/http"
)

// @title           Go Gin Starter API
// @version         1.0
// @description     Starter API with Gin, validator, and MongoDB.
// @BasePath        /
// @schemes         http
func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	gin.SetMode(cfg.GinMode)

	logger, _ := zap.NewProduction()
	if cfg.AppEnv == "development" {
		logger, _ = zap.NewDevelopment()
	}
	defer logger.Sync()

	m, err := db.Connect(cfg.MongoURI, cfg.MongoDB)
	if err != nil {
		log.Fatalf("mongo: %v", err)
	}
	defer m.Close()

	httpserver.SetupSwagger()
	r := httpserver.NewRouter(m.DB, m.Client, logger)

	addr := ":" + cfg.AppPort
	fmt.Println("listening on", addr)
	if err := r.Run(addr); err != nil {
		fmt.Fprintln(os.Stderr, "server error:", err)
	}
}
