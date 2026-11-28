package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

type Config struct {
	MongoURI   string
	DBName     string
	JWTSecret  string
	JWTExpiry  int
	HTTPPort   string
	HTTPSPort  string
	EnableHTTPS bool
	TLSCertFile string
	TLSKeyFile  string
	AutoTLS     bool
	Currency    string
	DefaultLang string
	SeedAdminUser string
	SeedAdminPass string
}

func Load() *Config {
	_ = godotenv.Load()

	return &Config{
		MongoURI:      getEnv("MONGODB_URI", "mongodb://localhost:27017/?replicaSet=rs0"),
		DBName:        getEnv("DB_NAME", "stok_takip"),
		JWTSecret:     getEnv("JWT_SECRET", "default-secret-change-me"),
		JWTExpiry:     getEnvInt("JWT_EXPIRY_HOURS", 72),
		HTTPPort:      getEnv("HTTP_PORT", "3000"),
		HTTPSPort:     getEnv("HTTPS_PORT", "3443"),
		EnableHTTPS:   getEnvBool("ENABLE_HTTPS", false),
		TLSCertFile:   getEnv("TLS_CERT_FILE", ""),
		TLSKeyFile:    getEnv("TLS_KEY_FILE", ""),
		AutoTLS:       getEnvBool("AUTO_TLS", true),
		Currency:      getEnv("DEFAULT_CURRENCY", "₼"),
		DefaultLang:   getEnv("DEFAULT_LANG", "tr"),
		SeedAdminUser: getEnvAny("admin", "SEED_ADMIN_USERNAME", "SUPER_ADMIN_USERNAME"),
		SeedAdminPass: getEnvAny("admin123", "SEED_ADMIN_PASSWORD", "SUPER_ADMIN_PASSWORD"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvAny(fallback string, keys ...string) string {
	for _, key := range keys {
		if v := os.Getenv(key); v != "" {
			return v
		}
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	if v := os.Getenv(key); v != "" {
		if b, err := strconv.ParseBool(v); err == nil {
			return b
		}
	}
	return fallback
}
