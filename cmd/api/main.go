package main

import (
	"log"
	"time"

	"article-service/internal/app"
	"article-service/internal/config"
	"article-service/internal/db"
	"article-service/internal/posts"

	"github.com/gin-contrib/cors"
)

func main() {
	cfg := config.Load()

	mysqlDB, err := db.NewMySQL(cfg.MySQLDsn)
	if err != nil {
		log.Fatal(err)
	}
	defer mysqlDB.Close()

	if err := db.AutoMigrate(mysqlDB); err != nil {
		log.Fatal(err)
	}

	repo := posts.NewRepository(mysqlDB)
	svc := posts.NewService(repo)
	handler := posts.NewHandler(svc)

	server := app.NewHTTPServer(cfg.GinMode, nil)

	// set CORS policy
	server.Engine.Use(cors.New(cors.Config{
		AllowOrigins: cfg.CORSAllowOrigins,
		AllowMethods: []string{
			"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS",
		},
		AllowHeaders: []string{
			"Origin",
			"Content-Type",
			"Authorization",
			"Accept",
			"X-Requested-With",
		},
		ExposeHeaders:    []string{"Content-Length"},
		AllowCredentials: true,
		MaxAge:           12 * time.Hour,
	}))

	// register routes
	handler.Register(server.Engine)

	log.Fatal(server.Engine.Run(":" + cfg.Port))
}
