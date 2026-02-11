package config

import (
	"log"
	"os"

	"github.com/joho/godotenv"
)

type Config struct {
	DBHost        string
	DBPort        string
	DBUser        string
	DBPass        string
	DBName        string
	QuestDBURL    string
	BrainURL      string
	Env           string
	KiteAPIKey    string
	KiteAPISecret string
	KiteRedirect  string
}

func LoadConfig() *Config {
	err := godotenv.Load()
	if err != nil {
		log.Println("No .env file found, using system environment variables")
	}

	return &Config{
		DBHost:        getEnv("DB_HOST", "localhost"),
		DBPort:        getEnv("DB_PORT", "5432"),
		DBUser:        getEnv("DB_USER", "postgres"),
		DBPass:        getEnv("DB_PASS", "021103"),
		DBName:        getEnv("DB_NAME", "postgres"),
		QuestDBURL:    getEnv("QUESTDB_URL", "postgres://admin:quest@localhost:8812/qdb?sslmode=disable"),
		BrainURL:      getEnv("BRAIN_URL", "localhost:50051"),
		Env:           getEnv("ENV", "DEV"),
		KiteAPIKey:    getEnv("KITE_API_KEY", ""),
		KiteAPISecret: getEnv("Kite_API_SECRET", ""),
		KiteRedirect:  getEnv("KITE_REDIRECT_URL", "http://localhost:8080/api/kite/callback"),
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}
