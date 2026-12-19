package config

import (
	"encoding/json"
	"os"
	"path/filepath"
)

// FilterState holds the persisted filter selections
type FilterState struct {
	Sprint   string `json:"sprint"`
	State    string `json:"state"`
	Assigned string `json:"assigned"`
	Area     string `json:"area"`

	Repository           string   `json:"repository,omitempty"`
	CodeRepository       string   `json:"code_repository,omitempty"`
	FavoriteRepositories []string `json:"favorite_repositories,omitempty"`
	FavoriteReleases     []int    `json:"favorite_releases,omitempty"`

	MergePreferences map[string]MergePreference `json:"merge_preferences,omitempty"`
}

type MergePreference struct {
	Strategy            string `json:"strategy"`
	DeleteSourceBranch  bool   `json:"delete_source_branch"`
	TransitionWorkItems bool   `json:"transition_work_items"`
}

// getStatePath returns the path to the state file
func getStatePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".config", "lazyado", "state.json"), nil
}

// LoadFilterState loads the persisted filter state
func LoadFilterState() (*FilterState, error) {
	statePath, err := getStatePath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(statePath)
	if err != nil {
		if os.IsNotExist(err) {
			// Return default state if file doesn't exist
			return &FilterState{
				Sprint:   "current",
				State:    "all",
				Assigned: "me",
				Area:     "all",
			}, nil
		}
		return nil, err
	}

	var state FilterState
	if err := json.Unmarshal(data, &state); err != nil {
		// Return default state if file is corrupted
		return &FilterState{
			Sprint:   "current",
			State:    "all",
			Assigned: "me",
			Area:     "all",
		}, nil
	}

	return &state, nil
}

// SaveFilterState saves the filter state to disk
func SaveFilterState(state *FilterState) error {
	statePath, err := getStatePath()
	if err != nil {
		return err
	}

	// Ensure directory exists
	dir := filepath.Dir(statePath)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(statePath, data, 0600)
}
