package main

import (
	"booking-backend/internal/database"
	"booking-backend/internal/delivery/http"
	"fmt"
)

func main() {
	fmt.Println("Initializing database")
	database.InitDB()
	fmt.Println("Starting server on port: 8080")
	engine := http.NewRouter()
	engine.Run()
}
