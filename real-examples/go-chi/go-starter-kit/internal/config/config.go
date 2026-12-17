package config

import (
	"io/ioutil"
	"os"
	"strings"

	"github.com/qreasio/go-starter-kit/pkg/log"
	"gopkg.in/yaml.v2"
)

// Config holds data for application configuration
type Config struct {
	Server *Server   `yaml:"server,omitempty"`
	DB     *Database `yaml:"database,omitempty"`
}

// Database holds data for database configuration. It is unused at runtime:
// all repositories in this demo are backed by memory.
type Database struct {
	Dsn string `yaml:"dsn,omitempty"`
}

// Server holds data for server configuration
type Server struct {
	Port string `yaml:"port,omitempty"`
}

func normalizePort(value string) string {
	value = strings.TrimSpace(value)
	if value == "" {
		return ":8080"
	}
	if !strings.Contains(value, ":") {
		return ":" + value
	}
	return value
}

// Load returns config from yaml and environment variables. No database
// connection settings are required.
func Load(file string, logger log.Logger) (*Config, error) {
	logger.Infof("loading config file : %s \n", file)

	c := Config{}
	if rawcfg, err := ioutil.ReadFile(file); err == nil {
		if err := yaml.Unmarshal(rawcfg, &c); err != nil {
			logger.Errorf("error on json marshall of config file : %s \n", file)
			return nil, err
		}
	} else {
		logger.Errorf("error reading config file : %s \n", file)
		return nil, err
	}

	if c.Server == nil {
		c.Server = &Server{}
	}

	// PORT is a generic alias; APP_PORT takes precedence when both are set.
	if port := os.Getenv("APP_PORT"); port != "" {
		c.Server.Port = port
	} else if port := os.Getenv("PORT"); port != "" {
		c.Server.Port = port
	}
	c.Server.Port = normalizePort(c.Server.Port)

	return &c, nil
}
