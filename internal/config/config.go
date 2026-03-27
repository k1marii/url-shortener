package config

import "os"

type Config struct {
	HTTPPort string
	DBURL    string
}

func Load() Config {
	httpPort := os.Getenv("HTTP_PORT")
	if httpPort == "" {
		httpPort = ":8080"
	}

	dbURL := os.Getenv("DB_URL")
	if dbURL == "" {
		dbURL = "postgres://postgres:postgres@localhost:5432/url_shortener?sslmode=disable"
	}

	return Config{
		HTTPPort: httpPort,
		DBURL:    dbURL,
	}
}
