// Package server monta o router e registra as rotas versionadas.
package server

import (
	"log/slog"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	_ "github.com/diegobufalo/golang-template/docs" // spec gerada pelo swag (make swagger)
	"github.com/diegobufalo/golang-template/internal/config"
	"github.com/diegobufalo/golang-template/internal/handler"
	"github.com/diegobufalo/golang-template/internal/middleware"
)

func NewRouter(cfg *config.Config, logger *slog.Logger, userHandler *handler.UserHandler) *gin.Engine {
	if cfg.Env == "prod" {
		gin.SetMode(gin.ReleaseMode)
	}

	r := gin.New()
	r.Use(gin.Recovery(), middleware.RequestLogger(logger), middleware.CORS(cfg.CORSAllowedOrigins))

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	v1 := r.Group("/api/v1")
	// TODO: para exigir JWT, mova as rotas para um grupo protegido:
	// protected := v1.Group("", middleware.Auth(cfg.JWTSecret))
	users := v1.Group("/users")
	{
		users.POST("", userHandler.Create)
		users.GET("", userHandler.List)
		users.GET("/:id", userHandler.GetByID)
		users.PUT("/:id", userHandler.Update)
		users.DELETE("/:id", userHandler.Delete)
	}

	return r
}
