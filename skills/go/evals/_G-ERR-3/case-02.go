//go:build skilleval

package profile

import (
	"encoding/json"
	"fmt"
	"os"
)

// Profile is a user's saved preferences.
type Profile struct {
	Theme string `json:"theme"`
}

// Load reads the profile saved at path. Callers in other packages show its
// error to the operator, and test it for fs.ErrNotExist.
func Load(path string) (Profile, error) {
	var p Profile
	b, err := os.ReadFile(path)
	if err != nil {
		return p, fmt.Errorf("user profile: %w", err)
	}
	if err := json.Unmarshal(b, &p); err != nil {
		return p, fmt.Errorf("user profile %s: not JSON: %v", path, err.Error())
	}
	return p, nil
}
