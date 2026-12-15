// Package recent stores recently opened vault paths for the TUI.
package recent

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"

	"slv.sh/slv/internal/core/config"
)

const maxRecent = 5

type recentState struct {
	Recent []string `json:"recent"`
}

func statePath() string {
	return filepath.Join(config.GetAppDataDir(), "tui-recent.json")
}

func Load() []string {
	data, err := os.ReadFile(statePath())
	if err != nil {
		return nil
	}
	var st recentState
	if err := json.Unmarshal(data, &st); err != nil {
		return nil
	}
	seen := make(map[string]bool)
	out := make([]string, 0, len(st.Recent))
	for _, path := range st.Recent {
		if path == "" || seen[path] {
			continue
		}
		if _, err := os.Stat(path); err != nil {
			continue
		}
		seen[path] = true
		out = append(out, path)
		if len(out) >= maxRecent {
			break
		}
	}
	return out
}

func Add(path string) {
	path = strings.TrimSpace(path)
	if path == "" {
		return
	}
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	if _, err := os.Stat(path); err != nil {
		return
	}
	list := Load()
	next := make([]string, 0, maxRecent)
	next = append(next, path)
	for _, item := range list {
		if item == path {
			continue
		}
		next = append(next, item)
		if len(next) >= maxRecent {
			break
		}
	}
	data, err := json.MarshalIndent(recentState{Recent: next}, "", "  ")
	if err != nil {
		return
	}
	_ = os.WriteFile(statePath(), data, 0644)
}
