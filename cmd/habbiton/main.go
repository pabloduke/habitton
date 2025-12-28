package main

import (
	"habitton/internal/database"
	"habitton/internal/menu"
	"log"
	"os"

	"github.com/pabloduke/naviterm"
)

func main() {
	// MongoDB connection URI (can be set via environment variable)
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	// Database name
	dbName := os.Getenv("MONGODB_DATABASE")
	if dbName == "" {
		dbName = "habitton"
	}

	// Connect to MongoDB
	db, err := database.NewMongoDB(mongoURI, dbName)
	if err != nil {
		log.Fatalf("Failed to connect to MongoDB: %v", err)
	}
	defer func(db *database.MongoDB) {
		err := db.Close()
		if err != nil {
			log.Fatal(err)
		}
	}(db)

	err = naviterm.Init()
	defer naviterm.Close()

	naviterm.ClearArea(0, 0, 100, 100)
	mainMenuSelection := naviterm.GetMenuInput(10, 10, menu.MainMenu())

	if mainMenuSelection == menu.QuiteMenuItem() {
		naviterm.PrintText(10, 15, "Goodbye")
		naviterm.PrintTextWithSpinner(10, 16, "Press any key to exit")
	}

	if mainMenuSelection == menu.ListAllMenuItem() {
		listItems := database.ListAll(db)
		listAllResultMenu := menu.ListAllMenu()
		listAllResultMenu.MenuItems = append(listAllResultMenu.MenuItems, listItems...)
		naviterm.GetMenuInput(30, 10, listAllResultMenu)
		naviterm.PrintTextWithSpinner(10, 40, "Press any key to continue")
	}
}
