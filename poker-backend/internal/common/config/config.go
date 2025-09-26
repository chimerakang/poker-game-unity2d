package config

import (
	"fmt"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/spf13/viper"
)

type Config struct {
	Environment string         `mapstructure:"environment"`
	Server      ServerConfig   `mapstructure:"server"`
	Database    DatabaseConfig `mapstructure:"database"`
	Redis       RedisConfig    `mapstructure:"redis"`
	JWT         JWTConfig      `mapstructure:"jwt"`
	Game        GameConfig     `mapstructure:"game"`
	Log         LogConfig      `mapstructure:"log"`
}

type ServerConfig struct {
	AuthServicePort  string `mapstructure:"auth_service_port"`
	UserServicePort  string `mapstructure:"user_service_port"`
	GameServicePort  string `mapstructure:"game_service_port"`
	TableServicePort string `mapstructure:"table_service_port"`
	GatewayPort      string `mapstructure:"gateway_port"`
	ReadTimeout      int    `mapstructure:"read_timeout"`
	WriteTimeout     int    `mapstructure:"write_timeout"`
}

type DatabaseConfig struct {
	Host         string `mapstructure:"db_host"`
	Port         string `mapstructure:"db_port"`
	Name         string `mapstructure:"db_name"`
	User         string `mapstructure:"db_user"`
	Password     string `mapstructure:"db_password"`
	SSLMode      string `mapstructure:"db_ssl_mode"`
	MaxOpenConns int    `mapstructure:"db_max_open_conns"`
	MaxIdleConns int    `mapstructure:"db_max_idle_conns"`
}

type RedisConfig struct {
	Host     string `mapstructure:"redis_host"`
	Port     string `mapstructure:"redis_port"`
	Password string `mapstructure:"redis_password"`
	DB       int    `mapstructure:"redis_db"`
}

type JWTConfig struct {
	Secret              string `mapstructure:"jwt_secret"`
	AccessTokenExpire   int    `mapstructure:"jwt_access_token_expire"`
	RefreshTokenExpire  int    `mapstructure:"jwt_refresh_token_expire"`
}

type GameConfig struct {
	MaxTablesPerUser    int `mapstructure:"max_tables_per_user"`
	MaxPlayersPerTable  int `mapstructure:"max_players_per_table"`
	DefaultTokens       int `mapstructure:"default_tokens"`
	ActionTimeoutSec    int `mapstructure:"action_timeout_sec"`
}

type LogConfig struct {
	Level string `mapstructure:"log_level"`
}

func LoadConfig() (*Config, error) {
	// Load .env file if exists
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, using environment variables")
	}

	viper.AutomaticEnv()
	viper.SetEnvPrefix("POKER")

	// Set defaults
	setDefaults()

	var config Config

	// Read from environment variables
	config = Config{
		Environment: getEnvOrDefault("ENVIRONMENT", "development"),
		Server: ServerConfig{
			AuthServicePort:  getEnvOrDefault("AUTH_SERVICE_PORT", "8001"),
			UserServicePort:  getEnvOrDefault("USER_SERVICE_PORT", "8002"),
			GameServicePort:  getEnvOrDefault("GAME_SERVICE_PORT", "8003"),
			TableServicePort: getEnvOrDefault("TABLE_SERVICE_PORT", "8004"),
			GatewayPort:      getEnvOrDefault("GATEWAY_PORT", "8000"),
			ReadTimeout:      30,
			WriteTimeout:     30,
		},
		Database: DatabaseConfig{
			Host:         getEnvOrDefault("DB_HOST", "localhost"),
			Port:         getEnvOrDefault("DB_PORT", "5432"),
			Name:         getEnvOrDefault("DB_NAME", "poker_game"),
			User:         getEnvOrDefault("DB_USER", "poker"),
			Password:     getEnvOrDefault("DB_PASSWORD", "poker123"),
			SSLMode:      getEnvOrDefault("DB_SSL_MODE", "disable"),
			MaxOpenConns: 25,
			MaxIdleConns: 5,
		},
		Redis: RedisConfig{
			Host:     getEnvOrDefault("REDIS_HOST", "localhost"),
			Port:     getEnvOrDefault("REDIS_PORT", "6379"),
			Password: getEnvOrDefault("REDIS_PASSWORD", "redis123"),
			DB:       0,
		},
		JWT: JWTConfig{
			Secret:             getEnvOrDefault("JWT_SECRET", "your-super-secret-jwt-key"),
			AccessTokenExpire:  3600,  // 1 hour
			RefreshTokenExpire: 604800, // 7 days
		},
		Game: GameConfig{
			MaxTablesPerUser:   3,
			MaxPlayersPerTable: 6,
			DefaultTokens:      1000,
			ActionTimeoutSec:   30,
		},
		Log: LogConfig{
			Level: getEnvOrDefault("LOG_LEVEL", "info"),
		},
	}

	return &config, nil
}

func setDefaults() {
	viper.SetDefault("environment", "development")
	viper.SetDefault("server.read_timeout", 30)
	viper.SetDefault("server.write_timeout", 30)
	viper.SetDefault("database.max_open_conns", 25)
	viper.SetDefault("database.max_idle_conns", 5)
	viper.SetDefault("game.max_tables_per_user", 3)
	viper.SetDefault("game.max_players_per_table", 6)
	viper.SetDefault("game.default_tokens", 1000)
	viper.SetDefault("game.action_timeout_sec", 30)
}

func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

func (c *Config) GetDSN() string {
	return fmt.Sprintf("host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Database.Host,
		c.Database.Port,
		c.Database.User,
		c.Database.Password,
		c.Database.Name,
		c.Database.SSLMode,
	)
}

func (c *Config) GetRedisAddr() string {
	return fmt.Sprintf("%s:%s", c.Redis.Host, c.Redis.Port)
}