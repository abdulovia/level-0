package main

import (
	"github.com/abdulovia/level-0/app/config"
	"github.com/abdulovia/level-0/app/logger"
	"go.uber.org/zap"
	"log"
)

func main() {
	cfg, err := config.LoadConfig("configs/config.yaml")
	if err != nil {
		log.Fatalf("Failed to load configs: %v", err)
	}

	if err := logger.Init(cfg.App.Environment, cfg.App.LogLevel); err != nil {
		log.Fatalf("Failed to initialize logger: %v", err)
	}
	defer logger.Sync()

	logger.Info("Application starting",
		zap.String("version", "1.0.0"),
		zap.String("environment", cfg.App.Environment),
	)

	logger.Debug("Configuration loaded",
		zap.String("host", cfg.Server.Host),
		zap.Int("port", cfg.Server.Port),
	)

}
