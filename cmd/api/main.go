package main

import (
	"log"

	"article-service/internal/app"
	"article-service/internal/config"
	"article-service/internal/db"
	"article-service/internal/posts"
)

func main() {
	cfg := config.Load()

	mysqlDB, err := db.NewMySQL(cfg.MySQLDsn)
	if err != nil {
		log.Fatal(err)
	}
	defer mysqlDB.Close()

	// migrate database
	if err := db.AutoMigrate(mysqlDB); err != nil {
		log.Fatal(err)
	}

	repo := posts.NewRepository(mysqlDB)
	svc := posts.NewService(repo)
	handler := posts.NewHandler(svc)

	server := app.NewHTTPServer(cfg.GinMode, handler)
	log.Fatal(server.Engine.Run(":" + cfg.Port))
}
