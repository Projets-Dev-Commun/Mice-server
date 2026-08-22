package main

import (
	"log"

	"github.com/gin-gonic/gin"

	"github.com/Projets-Dev-Commun/Mice-server/internal"
	"github.com/Projets-Dev-Commun/Mice-server/internal/config"
	"github.com/Projets-Dev-Commun/Mice-server/internal/handler"
	r "github.com/Projets-Dev-Commun/Mice-server/internal/repository"
	"github.com/Projets-Dev-Commun/Mice-server/internal/service"
	s "github.com/Projets-Dev-Commun/Mice-server/internal/service"
)

// @title           Mice Server API
// @version         1.0
// @description     Mice Server API
// @host            localhost:4242
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Type "Bearer" followed by a space and your JWT token
func main() {

	// 1. DB
	db, err := r.NewDB("mice.db")
	if err != nil {
		log.Fatalf("Failed to create/load db !")
	}

	// 2. Repositories
	userRepo := r.NewUserRepo(db)

	// 3. Services (inject dependencies)
	userService := s.NewUserService(userRepo)
	sessionService := s.NewSessionService(userService)

	// 4. Handlers
	userHandler := handler.NewUserHandler(userService)
	sessionHandler := handler.NewSessionHandler(sessionService)

	if err := service.GenerateOrLoadKeys(); err != nil {
		panic("ECDSA key: " + err.Error())
	}

	// load .env
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	// init gin engine
	// ReleaseMode for prod (less logs), Debug for dev
	if cfg.Env == "production" {
		gin.SetMode(gin.ReleaseMode)
	} else {
		gin.SetMode(gin.DebugMode) // Detailed logs for dev
	}

	// register routes
	/*api := router.Group("/api/v1")
	  {
	     api.GET("/users/:username/public-key", userHandler.GetPublicKeyByUsername)
	  }*/

	// 5. Router
	router := internal.SetupRouter(sessionHandler, userHandler)
	router.SetTrustedProxies(nil)

	// Start server
	log.Printf("Starting server in %s mode on port %s", cfg.Env, cfg.Port)
	if err := router.Run(":" + cfg.Port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
