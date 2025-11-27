package main

import (
	"andersonzero0/api-chat-secure/internal/api/handler"
	"andersonzero0/api-chat-secure/internal/config"
	"andersonzero0/api-chat-secure/internal/db"
	"andersonzero0/api-chat-secure/internal/middleware"
	"andersonzero0/api-chat-secure/internal/repository"
	"andersonzero0/api-chat-secure/internal/service"
	ws "andersonzero0/api-chat-secure/internal/websocket"
	"context"
	"errors"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	session, err := db.NewSession(cfg.CassandraHosts, cfg.Keyspace)
	if err != nil {
		log.Fatal(err)
	}
	defer session.Close()

	// Repositories
	userRepo := repository.NewUserRepo(session)
	messageRepo := repository.NewMessageRepo(session)

	// Services
	userSvc := service.NewUserService(userRepo)
	messageSvc := service.NewMessageService(messageRepo)
	jwtSvc := service.NewJWTService(cfg.JWTSecret)
	cryptoSvc := service.NewCryptoService()

	// WebSocket Hub
	hub := ws.NewHub()
	go hub.Run()

	// Handlers
	userHandler := handler.NewUserHandler(userSvc, jwtSvc)
	messageHandler := handler.NewMessageHandler(messageSvc, userSvc, cryptoSvc, hub)
	wsHandler := handler.NewWebSocketHandler(hub, jwtSvc)

	r := gin.Default()

	r.Use(cors.New(cors.Config{
		AllowAllOrigins:  true,
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Type", "Accept", "Authorization"},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: false,
		MaxAge:           12 * time.Hour,
	}))

	api := r.Group("/api")
	{
		v1 := api.Group("/v1")
		{
			// Public routes
			v1.POST("/auth/register", userHandler.CreateUser)
			v1.POST("/auth/login", userHandler.Login)

			v1.GET("/ws", wsHandler.HandleWebSocket)

			// Protected routes
			protected := v1.Group("")
			protected.Use(middleware.AuthMiddleware(jwtSvc))
			{
				protected.GET("/users/:id", userHandler.GetUser)
				protected.POST("/messages", messageHandler.SendMessage)
				protected.GET("/messages/conversation/:user_id", messageHandler.GetConversation)
			}
		}
	}

	srv := &http.Server{
		Addr:    ":" + cfg.Port,
		Handler: r,
	}

	go func() {
		log.Printf("listening on %s", srv.Addr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("listen: %s\n", err)
		}
	}()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt)
	<-quit
	log.Println("shutting down server...")
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}
}
