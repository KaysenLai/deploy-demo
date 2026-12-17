package config

import (
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
	"gorm.io/gorm"
)

// NewDatabase does not establish any external connection in this local/mock
// setup and returns a nil handle (callers degrade safely / use in-memory mocks).
func NewDatabase(viper *viper.Viper, log *logrus.Logger) *gorm.DB {
	log.Info("database disabled for local mock (in-memory only, no external connection)")
	return nil
}
