package window

import (
	"context"
	"fmt"
	"habitton/internal/data"
	"habitton/internal/database"
	"log"
	"time"
)

var activeWindowName = ""
var activePID = 0
var activeWindowStartTime = time.Now()
var activeWindowEndTime = time.Now()

func SetActiveWindow(activeWindow data.ActiveWindowData, db database.MongoDB) {
	activeWindowName = activeWindow.Title

	if activeWindow.PID != activePID {
		activeWindowEndTime = time.Now()
		activeWindow.ActiveTime = activeWindowEndTime.UnixMilli() - activeWindowStartTime.UnixMilli()
		println("New window detected: " + activeWindow.Title)
		fmt.Printf("ACTIVE TIME: %d \n", activeWindow.ActiveTime)

		collection := db.Database.Collection("active_windows")
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		// 5. Insert it
		_, err := collection.InsertOne(ctx, activeWindow)
		if err != nil {
			log.Fatal(err)
		}
		activePID = activeWindow.PID
		activeWindowStartTime = time.Now()
	} else {
		println("Same window detected: " + activeWindow.Title)
	}

}
