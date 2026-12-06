package router

import (
	"im/cmd/Day13/internal/handler"
	"im/cmd/Day13/internal/middleware"
	"net/http"

	"github.com/gin-gonic/gin"
)

func SetupRouter(userHandler *handler.UserHandler, jwtSecret []byte) *gin.Engine {
	r := gin.New()
	r.Use(
		middleware.RequestID(),
		middleware.Logger(),
		middleware.TimeDuration(),
		middleware.Recovery(),
	)
	r.GET("/panic", func(c *gin.Context) {
		panic("测试异常")
	})

	v1 := r.Group("/api/v1")
	users := v1.Group("/users")
	users.POST("", userHandler.CreateUser)
	users.GET("/:id", userHandler.GetUser)
	users.DELETE("/:id", userHandler.DeleteUser)
	users.POST("/register", userHandler.Register)
	users.POST("/login", userHandler.Login)
	users.POST("/refresh", userHandler.Refresh)
	users.GET("/profile", middleware.JWTAuth(jwtSecret), userHandler.Profile)

	admin := v1.Group("/admin")
	admin.Use(
		middleware.JWTAuth(jwtSecret),
		middleware.RequiredRole("admin"),
	)
	admin.GET("/ping", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"message": "管理员访问成功",
			"data": gin.H{
				"user_id":  c.GetInt64("user_id"),
				"username": c.GetString("username"),
			},
		})
	})
	return r
}
