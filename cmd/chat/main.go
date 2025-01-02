package main

import (
	"fmt"
	"os"

	"github.com/s1lentmol/grpc-chat/internal/app"
	"github.com/s1lentmol/grpc-chat/pkg/logger"
	"go.uber.org/zap"
)

var (
	// Version is the version of the application. Set during build time.
	Version = "dev"
)

func main() {
	// Print version information
	fmt.Printf("GRPCChatter %s\n", Version)

	// Run the application
	if err := app.Run(); err != nil {
		logger.Error("Application failed to start", zap.Error(err))
		// Ensure logger is flushed before exit
		_ = logger.Sync()
		os.Exit(1)
	}

	// Graceful exit
	_ = logger.Sync()
}
