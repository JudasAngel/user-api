package main

import (
	"context"
	"log"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/judasangel/user-api/internal/config"
	"github.com/judasangel/user-api/internal/controllers"
	"github.com/judasangel/user-api/internal/repository"
	"github.com/judasangel/user-api/internal/routes"
)

func main() {
	cfg := config.Load()

	pool, err := pgxpool.New(context.Background(), cfg.DatabaseURL())
	if err != nil {
		log.Fatalf("cannot create db pool: %v", err)
	}
	defer pool.Close()

	if err := pool.Ping(context.Background()); err != nil {
		log.Fatalf("cannot reach database: %v", err)
	}

	repo := repository.NewPostgresUserRepository(pool)
	uc := controllers.NewUserController(repo)
	router := routes.SetupRouter(uc)

	log.Fatal(router.Run(":" + cfg.Port))
}
