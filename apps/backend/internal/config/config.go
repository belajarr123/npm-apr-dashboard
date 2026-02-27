package config

import "os"

type Config struct {
	Port      string
	RedisAddr string
	OpenSearchHost     string // baru
	OpenSearchUsername string // baru
	OpenSearchPassword string // baru
}

func Load() Config {
	return Config{
		Port:      getEnv("PORT", "5000"),
		RedisAddr: getEnv("REDIS_ADDR", "redis:6379"),
		OpenSearchHost:     getEnv("OPENSEARCH_HOST", "https://10.10.10.10:9200"),
		OpenSearchUsername: getEnv("OPENSEARCH_USERNAME", "admin"),
		OpenSearchPassword: getEnv("OPENSEARCH_PASSWORD", "SecurityAppliance#2025!"),
	}
}

func getEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}