package router

import (
	"chatroom/internal/handlers"
	"chatroom/internal/middleware"

	"github.com/gin-gonic/gin"
)

type Dependencies struct {
	AuthHandler *handlers.AuthHandler
	RoomHandler *handlers.RoomHandler
	WSHandler   *handlers.WSHandler
	Auth        gin.HandlerFunc
}

func New(deps Dependencies) *gin.Engine {
	r := gin.Default()

	api := r.Group("/api/v1")
	{
		api.POST("/auth/register", deps.AuthHandler.Register)
		api.POST("/auth/login", deps.AuthHandler.Login)

		api.GET("/ws/rooms/:roomID", deps.WSHandler.Connect)

		protected := api.Group("")
		protected.Use(deps.Auth)
		{
			protected.GET("/me", deps.AuthHandler.Me)
			protected.POST("/rooms", deps.RoomHandler.CreateRoom)
			protected.GET("/rooms", deps.RoomHandler.ListRooms)
			protected.GET("/rooms/:roomID", deps.RoomHandler.GetRoom)
			protected.POST("/rooms/:roomID/join", deps.RoomHandler.JoinRoom)
			protected.GET("/rooms/:roomID/messages", deps.RoomHandler.History)
			protected.GET("/rooms/:roomID/online", deps.RoomHandler.OnlineUsers)
		}
	}

	_ = middleware.ContextUserID
	return r
}
