package main

import (
	"log"
	"github.com/your-username/car-rental/internal/server"
)

func main() {
	if err := server.Run(); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
