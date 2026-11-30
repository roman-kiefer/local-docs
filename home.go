package main

import (
	"embed"
	"errors"
	"os"
	"path/filepath"
	"runtime"
)

//go:embed all:.agents/skills config.example.json
var embeddedFS embed.FS

func dataDir(root, configured string) string {
	if configured == "" {
		return filepath.Join(root, "data")
	}
	if !filepath.IsAbs(configured) {
		return filepath.Join(root, configured)
	}
	return filepath.Clean(configured)
}

// defaultHome is the per-user directory used when nothing else selects a root.
func defaultHome() (string, error) {
	if runtime.GOOS == "windows" {
		if d := os.Getenv("LOCALAPPDATA"); d != "" {
			return filepath.Join(d, "local-docs"), nil
		}
	}
	d, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "local-docs"), nil
}

// resolveRoot picks the directory holding config.json: --root, LOCAL_DOCS_HOME,
// the working directory (if it already has a config.json), else the user default.
func resolveRoot(flagValue string) (string, error) {
	pick := flagValue
	if pick == "" {
		pick = os.Getenv("LOCAL_DOCS_HOME")
	}
	if pick == "" {
		if _, err := os.Stat("config.json"); err == nil {
			pick = "."
		}
	}
	if pick == "" {
		d, err := defaultHome()
		if err != nil {
			return "", err
		}
		pick = d
	}
	return filepath.Abs(pick)
}

var errNoExe = errors.New("cannot determine executable path")
