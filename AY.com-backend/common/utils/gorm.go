package utils

import (
	"io"
	"log"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/logger"
)

// GormConfig logs slow and failed SQL without its values, which include message bodies and password hashes.
func GormConfig(out io.Writer) *gorm.Config {
	return &gorm.Config{Logger: logger.New(log.New(out, "\r\n", log.LstdFlags), logger.Config{
		SlowThreshold:        200 * time.Millisecond,
		LogLevel:             logger.Warn,
		ParameterizedQueries: true,
	})}
}
