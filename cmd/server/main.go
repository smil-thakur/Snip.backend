// Command server boots the Snips API: loads configuration, initializes
// Firebase Admin (Auth + Firestore), wires every service's routes, and
// starts listening.
package main

import (
	"context"
	"log"

	"snips-backend/internal/config"
	"snips-backend/internal/firebasepkg"
	"snips-backend/internal/router"
)

func main() {
	cfg := config.Load()

	ctx := context.Background()
	clients, err := firebasepkg.New(ctx, cfg)
	if err != nil {
		log.Fatalf("failed to initialize firebase: %v", err)
	}

	engine := router.New(cfg, clients)

	log.Printf("snips backend listening on :%s", cfg.Port)
	if err := engine.Run(":" + cfg.Port); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}
