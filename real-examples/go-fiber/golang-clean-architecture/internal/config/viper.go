package config

import (
	"os"
	"strconv"
	"strings"

	"github.com/spf13/viper"
)

// NewViper loads config.json when present, falls back to in-memory defaults and
// allows environment variables (e.g. WEB_PORT / PORT) to override settings.
func NewViper() *viper.Viper {
	config := viper.New()

	config.SetDefault("app.name", "golang-clean-architecture")
	config.SetDefault("web.prefork", false)
	config.SetDefault("web.port", 3000)
	config.SetDefault("log.level", 6)

	config.SetConfigName("config")
	config.SetConfigType("json")
	config.AddConfigPath("./../")
	config.AddConfigPath("./")
	// Missing config.json is tolerated so the service can start without external files.
	if err := config.ReadInConfig(); err == nil {
		// loaded successfully
	}

	// PORT acts as a fallback port when WEB_PORT is not explicitly provided.
	if strings.TrimSpace(os.Getenv("WEB_PORT")) == "" {
		if p := strings.TrimSpace(os.Getenv("PORT")); p != "" {
			if parsed, err := strconv.Atoi(strings.TrimPrefix(p, ":")); err == nil && parsed > 0 {
				config.Set("web.port", parsed)
			}
		}
	}

	config.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	config.AutomaticEnv()

	return config
}
