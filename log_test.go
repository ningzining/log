package zlog

import (
	"testing"

	"github.com/rs/zerolog/log"
)

func TestInit(t *testing.T) {
	config := &Config{
		Dir:        "./tmp/logs",
		Filename:   "app",
		MaxSize:    10,
		MaxBackups: 30,
		MaxAge:     30,
		Compress:   false,
		Level:      "info",
	}
	err := Init(config)
	if err != nil {
		log.Error().Err(err).Msg("init logger failed")
	}

	log.Info().Msg("init logger success")
}
