package config

import (
  "strings"
  "time"

  "github.com/spf13/viper"
)

type Config struct {
  Env                      string
  MongoURI                 string
  SecretKey                string
  AccessTokenDuration      time.Duration
  CORSOrigins              []string
  APITitle                 string
  APIVersion               string
  APIContactName           string
  APIContactEmail          string
  ServerPort               string
}

var C Config

func Load() error {
  viper.SetConfigFile(".env")
  viper.AutomaticEnv()
  viper.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))

  // Defaults
  viper.SetDefault("ENV", "dev")
  viper.SetDefault("MONGO_URI", "mongodb://localhost:27017/gofast")
  viper.SetDefault("SECRET_KEY", "change-me-in-production")
  viper.SetDefault("ACCESS_TOKEN_DURATION_MINUTES", 30)
  viper.SetDefault("CORS_ORIGINS", "http://localhost:5173")
  viper.SetDefault("API_TITLE", "GoFast API")
  viper.SetDefault("API_VERSION", "v1.0.0")
  viper.SetDefault("API_CONTACT_NAME", "API Support")
  viper.SetDefault("API_CONTACT_EMAIL", "support@example.com")
  viper.SetDefault("SERVER_PORT", "8080")

  // Try to read .env file (ignore error if not found)
  _ = viper.ReadInConfig()

  C = Config{
    Env:                      viper.GetString("ENV"),
    MongoURI:                 viper.GetString("MONGO_URI"),
    SecretKey:                viper.GetString("SECRET_KEY"),
    AccessTokenDuration:      time.Duration(viper.GetInt("ACCESS_TOKEN_DURATION_MINUTES")) * time.Minute,
    CORSOrigins:              strings.Split(viper.GetString("CORS_ORIGINS"), ","),
    APITitle:                 viper.GetString("API_TITLE"),
    APIVersion:               viper.GetString("API_VERSION"),
    APIContactName:           viper.GetString("API_CONTACT_NAME"),
    APIContactEmail:          viper.GetString("API_CONTACT_EMAIL"),
    ServerPort:               viper.GetString("SERVER_PORT"),
  }

  return nil
}

func IsDev() bool {
  return strings.HasPrefix(C.Env, "dev")
}
