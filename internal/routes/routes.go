package routes

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/judasangel/user-api/internal/controllers"
)

func SetupRouter(uc *controllers.UserController) *gin.Engine {
	router := gin.Default()

	router.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})

	users := router.Group("/users")
	{
		users.GET("", uc.GetUsers)
		users.GET("/:id", uc.GetUser)
		users.POST("", uc.CreateUser)
		users.PUT("/:id", uc.UpdateUser)
		users.DELETE("/:id", uc.DeleteUser)
	}

	return router
}
