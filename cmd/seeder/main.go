package main

import (
	"database/sql"
	"log"
	"os"

	"github.com/joho/godotenv"
	"github.com/kristijorgji/goseeder"
	"github.com/xyloph0xy/gatau-be/internal/config"
	"github.com/xyloph0xy/gatau-be/internal/db"
	"github.com/xyloph0xy/gatau-be/internal/utils"
)

func main() {
	if os.Getenv("APP_ENV") == "" {
		if err := godotenv.Load(".env"); err != nil {
			log.Fatalf("Error loading env file: %s", err.Error())
		}
	}

	goseeder.WithSeeder(conProvider, func() {})
}

func conProvider() *sql.DB {
	log := utils.NewLogger()
	confg := config.NewConfig(log)

	db := db.NewPostgresDB(confg, log)

	if db == nil {
		log.Fatal().Msg("failed to connect to database")
		return  nil
	}

	return  db
}
