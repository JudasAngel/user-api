package main

import (
	"github.com/judasangel/user-api/internal/controllers"
	"github.com/judasangel/user-api/internal/repository"
	"github.com/judasangel/user-api/internal/routes"
)

func main() {
	repo := repository.NewMemoryUserRepository()
	uc := controllers.NewUserController(repo)
	router := routes.SetupRouter(uc)

	router.Run(":8080")
}
