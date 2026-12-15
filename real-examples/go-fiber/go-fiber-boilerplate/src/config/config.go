package config

import (
	"os"
	"strconv"
	"strings"

	"app/src/utils"

	"github.com/spf13/viper"
)

var (
	IsProd              bool
	AppHost             string
	AppPort             int
	JWTSecret           string
	JWTAccessExp        int
	JWTRefreshExp       int
	JWTResetPasswordExp int
	JWTVerifyEmailExp   int
	GoogleClientID      string
	GoogleClientSecret  string
	RedirectURL         string
)

func init() {
	loadConfig()

	// server configuration (bind all interfaces by default)
	IsProd = viper.GetString("APP_ENV") == "prod"
	AppHost = viper.GetString("APP_HOST")
	if AppHost == "" {
		AppHost = "0.0.0.0"
	}
	AppPort = viper.GetInt("APP_PORT")
	if AppPort == 0 {
		if p := strings.TrimPrefix(strings.TrimSpace(os.Getenv("PORT")), ":"); p != "" {
			if parsed, err := strconv.Atoi(p); err == nil && parsed > 0 {
				AppPort = parsed
			}
		}
	}
	if AppPort == 0 {
		AppPort = 3000
	}

	// jwt configuration (local placeholders; no external dependency)
	JWTSecret = viper.GetString("JWT_SECRET")
	if JWTSecret == "" {
		JWTSecret = "local-dev-jwt-secret-not-for-production"
	}
	JWTAccessExp = viper.GetInt("JWT_ACCESS_EXP_MINUTES")
	if JWTAccessExp == 0 {
		JWTAccessExp = 30
	}
	JWTRefreshExp = viper.GetInt("JWT_REFRESH_EXP_DAYS")
	if JWTRefreshExp == 0 {
		JWTRefreshExp = 30
	}
	JWTResetPasswordExp = viper.GetInt("JWT_RESET_PASSWORD_EXP_MINUTES")
	if JWTResetPasswordExp == 0 {
		JWTResetPasswordExp = 10
	}
	JWTVerifyEmailExp = viper.GetInt("JWT_VERIFY_EMAIL_EXP_MINUTES")
	if JWTVerifyEmailExp == 0 {
		JWTVerifyEmailExp = 10
	}

	// oauth2 placeholders (google login callback is disabled locally)
	GoogleClientID = viper.GetString("GOOGLE_CLIENT_ID")
	GoogleClientSecret = viper.GetString("GOOGLE_CLIENT_SECRET")
	RedirectURL = viper.GetString("REDIRECT_URL")
}

func loadConfig() {
	configPaths := []string{
		"./",     // For app
		"../../", // For test folder
	}

	for _, path := range configPaths {
		viper.SetConfigFile(path + ".env")

		if err := viper.ReadInConfig(); err == nil {
			utils.Log.Infof("Config file loaded from %s", path)
			break
		}
	}

	// allow environment variables to override configuration
	viper.AutomaticEnv()
}
