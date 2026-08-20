package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"chatroom/internal/config"
	"chatroom/internal/database"
	"chatroom/internal/handlers"
	"chatroom/internal/middleware"
	"chatroom/internal/models"
	"chatroom/internal/router"
	"chatroom/internal/services"
	chatws "chatroom/internal/websocket"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("load config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	db, err := database.NewMySQL(cfg.MySQLDSN)
	if err != nil {
		log.Fatalf("connect mysql: %v", err)
	}

	redisClient, err := database.NewRedis(ctx, cfg.RedisAddr, cfg.RedisPassword, cfg.RedisDB)
	if err != nil {
		log.Fatalf("connect redis: %v", err)
	}
	defer func() {
		if err := redisClient.Close(); err != nil {
			log.Printf("close redis: %v", err)
		}
	}()

	if err := db.AutoMigrate(&models.User{}, &models.Room{}, &models.RoomMember{}, &models.Message{}); err != nil {
		log.Fatalf("auto migrate: %v", err)
	}

	authSvc := services.NewAuthService(db, cfg.JWTSecret, cfg.JWTExpiresIn)
	roomSvc := services.NewRoomService(db, redisClient)
	messageSvc := services.NewMessageService(db, roomSvc)
	hub := chatws.NewHub(redisClient)
	go hub.Run(ctx)

	authHandler := handlers.NewAuthHandler(authSvc)
	roomHandler := handlers.NewRoomHandler(roomSvc, messageSvc)
	wsHandler := handlers.NewWSHandler(authSvc, roomSvc, messageSvc, hub, cfg.WSReadBufferSize, cfg.WSWriteBufferSize, cfg.WSAllowedOrigins)

	r := router.New(router.Dependencies{
		AuthHandler: authHandler,
		RoomHandler: roomHandler,
		WSHandler:   wsHandler,
		Auth:        middleware.AuthMiddleware(authSvc),
	})

	server := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: r,
	}

	go func() {
		log.Printf("chat backend listening on %s", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("server shutdown: %v", err)
	}
}
