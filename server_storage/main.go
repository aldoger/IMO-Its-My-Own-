package main

import (
	"imo-server-storage/src/config"
	"imo-server-storage/src/db"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {

	err := godotenv.Load()
	if err != nil {
		log.Fatal("Error loading .env file")
		os.Exit(1)
	}

	database := db.New()

	if err := db.Migrate(database); err != nil {
		log.Fatalf("Error migrating: %s", err.Error())
		os.Exit(1)
	}

	eng := config.Config(database)
	eng.Run(":8080")
}
