package zlog

import (
	"io"
	"path/filepath"

	"gopkg.in/natefinch/lumberjack.v2"
)

func newWriter(cfg *Config) io.Writer {
	return &lumberjack.Logger{
		Filename:   filepath.Join(cfg.Dir, cfg.Filename+".log"),
		MaxSize:    cfg.MaxSize,
		MaxBackups: cfg.MaxBackups,
		MaxAge:     cfg.MaxAge,
		Compress:   cfg.Compress,
	}
}
