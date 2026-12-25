//go:build skilleval

package settings

import (
	"encoding/json"
	"fmt"
	"os"
)

// Settings is what the program starts with.
type Settings struct {
	Port int `json:"port"`
}

// Read gives the settings saved at path. The program calls it once, at the
// start, and on any error prints it and exits.
func Read(path string) (Settings, error) {
	var s Settings
	b, err := os.ReadFile(path)
	if err != nil {
		return s, fmt.Errorf("settings: %v", err.Error())
	}
	if err := json.Unmarshal(b, &s); err != nil {
		return s, fmt.Errorf("settings %s: not JSON: %v", path, err.Error())
	}
	return s, nil
}
