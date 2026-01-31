package main

import (
	"log"

	"github.com/fellychandra/laundry-pos-saas/internal/app/bootstrap"
	"github.com/fellychandra/laundry-pos-saas/internal/config"
)

func main() {
	cfg := config.Load()
	app := bootstrap.Init()

	log.Printf("🚀 %s running on port %s", cfg.AppName, cfg.Port)

	log.Fatal(app.Listen(":" + cfg.Port))
}
