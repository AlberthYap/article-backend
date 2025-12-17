package config

import (
	"os"
	"strings"
)

type Config struct {
	Port     string
	MySQLDsn string
	GinMode  string // debug|release|test
}

func Load() Config {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		dsn = "root:password@tcp(127.0.0.1:3306)/article?parseTime=true&multiStatements=true"
	}

	mode := strings.ToLower(os.Getenv("GIN_MODE"))
	if mode == "" {
		mode = "debug"
	}

	return Config{
		Port:     port,
		MySQLDsn: dsn,
		GinMode:  mode,
	}
}
