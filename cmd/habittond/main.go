package main

import (
	"fmt"
	"habitton/internal/database"
	"habitton/internal/window"
	"log"
	"os"
)

func main() {
	// MongoDB connection URI (can be set via environment variable)
	mongoURI := os.Getenv("MONGODB_URI")
	if mongoURI == "" {
		mongoURI = "mongodb://localhost:27017"
	}

	// Database name
	dbName := "habitton"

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

	for {
		activeWindow, err := window.GetActiveWindow()
		window.SetActiveWindow(activeWindow, *db)
		if err != nil {
			panic(err)
		}
		fmt.Println("TITLE: " + activeWindow.Title)
		fmt.Println("CLASS: " + activeWindow.Class)
		fmt.Printf("PID: %d \n", activeWindow.PID)

		window.SetActiveWindow(activeWindow, *db)
		//// 1. Connect to MongoDB
		//db, err = database.NewMongoDB("mongodb://localhost:27017", "myapp")
		//if err != nil {
		//	log.Fatal(err)
		//}
		////defer db.Close()
		//
		//// 2. Get collection
		//collection := db.Database.Collection("active_windows")
		//
		//// 3. Create context
		//ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		//defer cancel()
		//// 5. Insert it
		//_, err = collection.InsertOne(ctx, activeWindow)
		//if err != nil {
		//	log.Fatal(err)
		//}
		//
		//time.Sleep(5 * time.Second)
	}
}
