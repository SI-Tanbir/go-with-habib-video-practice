package main

import (
	"fmt"
	"log"

	"go-with-habib-video/infra/db"
)

func main() {
	fmt.Println("Testing database connection...")

	// Test the database connection
	database, err := db.NewConnection()
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	// Test the connection by pinging the database
	err = database.Ping()
	if err != nil {
		log.Fatal("Failed to ping database:", err)
	}

	fmt.Println("✅ Database connection successful!")

	// Close the connection
	defer database.Close()
}
