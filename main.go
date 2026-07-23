package main

import (
	"log"

	"dormitory-mgmt/config"
	"dormitory-mgmt/database"
	"dormitory-mgmt/routes"

	"github.com/gin-gonic/gin"
)

func main() {
	cfg := config.Load()

	if err := database.Connect(cfg); err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}

	r := gin.Default()
	routes.Setup(r, cfg)

	addr := "0.0.0.0:" + cfg.Port
	log.Printf("Dormitory management system running at http://localhost%s", addr)
	if err := r.Run(addr); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
