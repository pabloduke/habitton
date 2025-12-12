package internal

import (
	"bytes"
	"encoding/json"
	"fmt"
	"habitton/internal/data"
	"os/exec"
)

func GetActiveWindow() (data.ActiveWindowData, error) {
	cmd := exec.Command("hyprctl", "activewindow", "-j")

	var stdout bytes.Buffer
	var stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return data.ActiveWindowData{}, fmt.Errorf("hyprctl error: %v | stderr: %s", err, stderr.String())
	}

	var activeWindow data.ActiveWindowData
	json.Unmarshal([]byte(stdout.Bytes()), &activeWindow)

	return activeWindow, nil
}
