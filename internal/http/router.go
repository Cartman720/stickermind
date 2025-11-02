package http

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerfiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/cartman720/stickermind/docs"
	"github.com/cartman720/stickermind/internal/http/handlers"
	"github.com/cartman720/stickermind/internal/http/middleware"
	"github.com/cartman720/stickermind/internal/validation"

	"go.mongodb.org/mongo-driver/mongo"
	"go.uber.org/zap"
)

func NewRouter(db *mongo.Database, client *mongo.Client, log *zap.Logger) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery(), middleware.ZapLogger(log))

	// Health
	r.GET("/healthz", handlers.Liveness)
	r.GET("/readyz", handlers.Readiness(client))

	// Swagger
	r.GET("/swagger", func(c *gin.Context) {
		c.Redirect(http.StatusMovedPermanently, "/swagger/index.html")
	})

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerfiles.Handler))

	// Collections
	usersCol := db.Collection("users")

	// API v1
	api := r.Group("/api/v1")
	{
		api.POST("/users", handlers.CreateUser(usersCol, validation.V))
		// optional basic reads:
		api.GET("/users/:id", handlers.GetUser(usersCol))
	}

	return r
}

func SetupSwagger() {
	docs.SwaggerInfo.Title = "Go Gin Starter API"
	docs.SwaggerInfo.Version = "1.0"
	docs.SwaggerInfo.Description = "Starter API with Gin, validator, and MongoDB."
	docs.SwaggerInfo.BasePath = "/"
}
