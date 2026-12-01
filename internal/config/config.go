package config

import "os"

type Config struct {
	ServerPort string
	SQLitePath string
}

func Load() *Config {
	port := os.Getenv("SERVER_PORT")
	if port == "" {
		port = "8090"
	}
	path := os.Getenv("SQLITE_PATH")
	if path == "" {
		path = "./demo.db"
	}
	return &Config{
		ServerPort: port,
		SQLitePath: path,
	}
}
