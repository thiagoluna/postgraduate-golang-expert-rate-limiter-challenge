package configs

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

type conf struct {
	WebServerPort        string `mapstructure:"WEB_SERVER_PORT"`
	StorageStrategy      string `mapstructure:"STORAGE_STRATEGY"`
	RedisAddr            string `mapstructure:"REDIS_ADDR"`
	RedisPassword        string `mapstructure:"REDIS_PASSWORD"`
	RedisDB              int    `mapstructure:"REDIS_DB"`
	RateLimitIP          int    `mapstructure:"RATE_LIMIT_IP"`
	TokenLimits          string `mapstructure:"RATE_LIMIT_TOKENS"`
	BlockDurationSeconds int    `mapstructure:"BLOCK_DURATION_SECONDS"`
}

func LoadConfig(path string) (*conf, error) {
	var cfg *conf

	// Defaults garantem que o viper conheça todas as chaves, permitindo que
	// AutomaticEnv funcione mesmo sem o arquivo .env (ex: variáveis do docker-compose).
	viper.SetDefault("WEB_SERVER_PORT", "8080")
	viper.SetDefault("STORAGE_STRATEGY", "redis")
	viper.SetDefault("REDIS_ADDR", "localhost:6379")
	viper.SetDefault("REDIS_PASSWORD", "")
	viper.SetDefault("REDIS_DB", 0)
	viper.SetDefault("RATE_LIMIT_IP", 10)
	viper.SetDefault("RATE_LIMIT_TOKENS", "")
	viper.SetDefault("BLOCK_DURATION_SECONDS", 300)

	viper.SetConfigType("env")
	viper.AddConfigPath(path)
	viper.SetConfigFile(path + "/.env")
	viper.AutomaticEnv()
	// O .env é opcional: se não existir, valem os defaults e as variáveis de ambiente.
	_ = viper.ReadInConfig()

	err := viper.Unmarshal(&cfg)
	if err != nil {
		return nil, err
	}
	return cfg, nil
}

// ParseTokenLimits converte "token1:100,token2:50" em um map token -> limite.
func ParseTokenLimits(value string) (map[string]int, error) {
	tokens := make(map[string]int)
	if strings.TrimSpace(value) == "" {
		return tokens, nil
	}
	for _, item := range strings.Split(value, ",") {
		parts := strings.Split(strings.TrimSpace(item), ":")
		if len(parts) != 2 {
			return nil, fmt.Errorf("invalid RATE_LIMIT_TOKENS entry (expected token:limit): %s", item)
		}
		limit, err := strconv.Atoi(parts[1])
		if err != nil || limit <= 0 {
			return nil, fmt.Errorf("invalid RATE_LIMIT_TOKENS entry (expected token:limit): %s", item)
		}
		tokens[parts[0]] = limit
	}
	return tokens, nil
}
