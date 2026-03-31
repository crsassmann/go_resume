package main

import (
	"go-resume/config"
	"go-resume/routes"
	"log"
)

func main() {
	// Initialize Config
	config.LoadConfig()

	// Setup Router
	r := routes.SetupRouter()

	// Run Server
	log.Println("Server starting on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
