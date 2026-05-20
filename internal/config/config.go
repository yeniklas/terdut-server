package config

import "os"

type Config struct {
	Addr   string
	DBPath string
}

func Load() Config {
	addr := os.Getenv("TERDUT_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	dbPath := os.Getenv("TERDUT_DB_PATH")
	if dbPath == "" {
		dbPath = "terdut.db"
	}
	return Config{Addr: addr, DBPath: dbPath}
}
