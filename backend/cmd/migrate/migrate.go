package main

import (
	"backend/config"
	"log"
	"os"

	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()

	db, err := config.InitDB()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Read schema file
	schema, err := os.ReadFile("migrations/schema.sql")
	if err != nil {
		log.Fatal("Failed to read schema file:", err)
	}

	// Execute schema
	_, err = db.Exec(string(schema))
	if err != nil {
		log.Fatal("Failed to execute schema:", err)
	}

	log.Println("Migration completed successfully!")
}
