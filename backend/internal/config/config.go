package config

import (
	"os"
	"strconv"
	"time"
)

// Config holds all configuration for the application.
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
	OSS      OSSConfig
	SMS      SMSConfig
}

type ServerConfig struct {
	Port         int
	Mode         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

type DatabaseConfig struct {
	Host     string
	Port     int
	User     string
	Password string
	DBName   string
	SSLMode  string
}

type RedisConfig struct {
	Host     string
	Port     int
	Password string
	DB       int
}

type JWTConfig struct {
	Secret      string
	ExpireHours int
}

type OSSConfig struct {
	Provider     string
	Bucket       string
	Endpoint     string
	AccessKey    string
	AccessSecret string
}

type SMSConfig struct {
	Provider     string
	SignName     string
	TemplateCode string
}

// Load creates a Config from environment variables with sensible defaults.
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         getEnvInt("SERVER_PORT", 8080),
			Mode:         getEnv("SERVER_MODE", "debug"),
			ReadTimeout:  30 * time.Second,
			WriteTimeout: 30 * time.Second,
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "127.0.0.1"),
			Port:     getEnvInt("DB_PORT", 5432),
			User:     getEnv("DB_USER", "le0lvj"),
			Password: getEnv("DB_PASSWORD", "le0lvj123"),
			DBName:   getEnv("DB_NAME", "le0lvj"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Redis: RedisConfig{
			Host:     getEnv("REDIS_HOST", "127.0.0.1"),
			Port:     getEnvInt("REDIS_PORT", 6379),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			Secret:      getEnv("JWT_SECRET", "le0lvj-dev-secret"),
			ExpireHours: getEnvInt("JWT_EXPIRE_HOURS", 168),
		},
		OSS: OSSConfig{
			Provider:     getEnv("OSS_PROVIDER", "aliyun"),
			Bucket:       getEnv("OSS_BUCKET", "le0lvj"),
			Endpoint:     getEnv("OSS_ENDPOINT", ""),
			AccessKey:    getEnv("OSS_ACCESS_KEY", ""),
			AccessSecret: getEnv("OSS_ACCESS_SECRET", ""),
		},
		SMS: SMSConfig{
			Provider:     getEnv("SMS_PROVIDER", "aliyun"),
			SignName:     getEnv("SMS_SIGN_NAME", "乐龄旅居"),
			TemplateCode: getEnv("SMS_TEMPLATE_CODE", ""),
		},
	}
}

// DSN returns the PostgreSQL connection string.
func (d DatabaseConfig) DSN() string {
	return "host=" + d.Host +
		" port=" + strconv.Itoa(d.Port) +
		" user=" + d.User +
		" password=" + d.Password +
		" dbname=" + d.DBName +
		" sslmode=" + d.SSLMode
}

// Addr returns the Redis address.
func (r RedisConfig) Addr() string {
	return r.Host + ":" + strconv.Itoa(r.Port)
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if val := os.Getenv(key); val != "" {
		if i, err := strconv.Atoi(val); err == nil {
			return i
		}
	}
	return fallback
}
