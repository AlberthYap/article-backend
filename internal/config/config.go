package config

import (
	"os"
	"strings"
)

type Config struct {
	Port             string
	MySQLDsn         string
	GinMode          string // debug|release|test
	CORSAllowOrigins []string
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

	corsAllowOrigins := strings.Split(
		getEnv("CORS_ALLOW_ORIGINS", "http://localhost:5173"),
		",",
	)

	return Config{
		Port:             port,
		MySQLDsn:         dsn,
		GinMode:          mode,
		CORSAllowOrigins: corsAllowOrigins,
	}
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
