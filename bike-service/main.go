package main

import (
	"bike-service/routes"
	"log"
)

// initialise a gin server
func main() {
	r := routes.SetupRouter()

	log.Println("Starting server on :8080")
	if err := r.Run(":8080"); err != nil {
		log.Fatal("Failed to start server:", err)
	}
}
