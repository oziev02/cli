package main

import (
	"flag"
	"log"
	"os"
	"os/signal"
	"syscall"

	"github.com/oziev02/cli/internal/application"
	"github.com/oziev02/cli/internal/infrastructure/network"
)

func main() {
	address := flag.String("address", ":8080", "Server address to listen on")
	flag.Parse()

	// Create services
	grepService := application.NewGrepService()
	serverService := application.NewServerService(grepService)

	// Create and start server
	server := network.NewGrepServer(*address, serverService)

	if err := server.Start(); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}

	// Setup graceful shutdown
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)

	<-sigChan
	log.Println("Shutting down server...")

	if err := server.Stop(); err != nil {
		log.Fatalf("Error stopping server: %v", err)
	}
}

