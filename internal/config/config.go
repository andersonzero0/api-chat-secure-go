package config

import (
	"github.com/joho/godotenv"
	"os"
	"strings"
)

type Config struct {
	CassandraHosts []string
	Keyspace       string
	Port           string
	JWTSecret      string
}

func Load() (*Config, error) {
	_ = godotenv.Load()

	port := getEnv("PORT", "3002")
	jwt := getEnv("JWT_SECRET", "secret")
	hosts := getEnv("CASSANDRA_HOSTS", "localhost")
	keyspace := getEnv("CASSANDRA_KEYSPACE", "api-chat-secure")

	return &Config{
		CassandraHosts: strings.Split(hosts, ","),
		Keyspace:       keyspace,
		Port:           port,
		JWTSecret:      jwt,
	}, nil
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
