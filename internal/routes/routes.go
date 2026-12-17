package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/judasangel/user-api/internal/controllers"
	"github.com/judasangel/user-api/internal/middleware"
	"golang.org/x/time/rate"
)

func SetupRouter(uc *controllers.UserController) *gin.Engine {
	router := gin.Default()

	// /health doesn't have a limit, so that the Docker healthcheck never fails due to this middleware.
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 10 petitions per second per IP, with bursts of up to 20
	users := router.Group("/users", middleware.RateLimit(rate.Limit(10), 20))
	{
		users.GET("", uc.GetUsers)
		users.GET("/:id", uc.GetUser)
		users.POST("", uc.CreateUser)
		users.PUT("/:id", uc.UpdateUser)
		users.DELETE("/:id", uc.DeleteUser)
	}

	return router
}
