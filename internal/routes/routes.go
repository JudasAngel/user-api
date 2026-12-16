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

	// /health no tiene límite, para que el healthcheck de Docker nunca falle por esto
	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	// 10 peticiones por segundo por IP, con ráfagas de hasta 20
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
