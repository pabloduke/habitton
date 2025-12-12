package main

import (
	"fmt"
	"habitton/internal"
)

func main() {
	activeWindow, err := internal.GetActiveWindow()

	if err != nil {
		panic(err)
	}
	fmt.Println("TITLE: " + activeWindow.Title)
	fmt.Println("CLASS: " + activeWindow.Class)
	fmt.Println("PID: " + string(activeWindow.PID))
}
