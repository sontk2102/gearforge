// Command seed runs migrations + idempotent demo seed, then exits.
package main

import (
	"context"
	"log"
	"os"

	"gearforge/backend/internal/config"
	"gearforge/backend/internal/store"
)

func main() {
	cfg := config.Load()
	ctx := context.Background()
	st, err := store.New(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal("connect: ", err)
	}
	defer st.Pool.Close()
	dir, err := store.FindMigrationsDir(cfg.MigrationsDir)
	if err != nil {
		log.Fatal(err)
	}
	if err := st.Migrate(ctx, dir); err != nil {
		log.Fatal("migrate: ", err)
	}
	if err := st.SeedDemo(ctx); err != nil {
		log.Fatal("seed: ", err)
	}
	log.Println("seed done (demo data)")
	os.Exit(0)
}
