package agent

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"

	"github.com/henrygd/beszel/agent/utils"
)

// GetDataDir returns the path to the data directory for the agent and an error
// if the directory is not valid. Attempts to find the optimal data directory if
// no data directories are provided.
func GetDataDir(dataDirs ...string) (string, error) {
	if len(dataDirs) > 0 {
		return testDataDirs(dataDirs)
	}

	dataDir, _ := utils.GetEnv("DATA_DIR")
	if dataDir != "" {
		dataDirs = append(dataDirs, dataDir)
	}

	// Vial locations first, then Beszel's so an existing agent keeps its
	// identity after switching to Vial (1:1 migration).
	var defaults []string
	if runtime.GOOS == "windows" {
		for _, base := range []string{os.Getenv("APPDATA"), os.Getenv("LOCALAPPDATA")} {
			defaults = append(defaults, filepath.Join(base, "vial-agent"), filepath.Join(base, "beszel-agent"))
		}
	} else {
		defaults = append(defaults, "/var/lib/vial-agent", "/var/lib/beszel-agent")
		if homeDir, err := os.UserHomeDir(); err == nil {
			defaults = append(defaults, filepath.Join(homeDir, ".config", "vial"), filepath.Join(homeDir, ".config", "beszel"))
		}
	}
	// An explicit DATA_DIR always wins; among the defaults, one that already
	// holds agent state beats an empty one (e.g. Vial's image VOLUME next to a
	// mounted Beszel data volume).
	if dataDir == "" {
		for _, path := range defaults {
			if valid, _ := isValidDataDir(path, false); valid && dirHasEntries(path) {
				return path, nil
			}
		}
	}
	dataDirs = append(dataDirs, defaults...)
	return testDataDirs(dataDirs)
}

// dirHasEntries reports whether path is a directory with at least one entry.
func dirHasEntries(path string) bool {
	entries, err := os.ReadDir(path)
	return err == nil && len(entries) > 0
}

func testDataDirs(paths []string) (string, error) {
	// first check if the directory exists and is writable
	for _, path := range paths {
		if valid, _ := isValidDataDir(path, false); valid {
			return path, nil
		}
	}
	// if the directory doesn't exist, try to create it
	for _, path := range paths {
		exists, _ := directoryExists(path)
		if exists {
			continue
		}

		if err := os.MkdirAll(path, 0755); err != nil {
			continue
		}

		// Verify the created directory is actually writable
		writable, _ := directoryIsWritable(path)
		if !writable {
			continue
		}

		return path, nil
	}

	return "", errors.New("data directory not found")
}

func isValidDataDir(path string, createIfNotExists bool) (bool, error) {
	exists, err := directoryExists(path)
	if err != nil {
		return false, err
	}

	if !exists {
		if !createIfNotExists {
			return false, nil
		}
		if err = os.MkdirAll(path, 0755); err != nil {
			return false, err
		}
	}

	// Always check if the directory is writable
	writable, err := directoryIsWritable(path)
	if err != nil {
		return false, err
	}
	return writable, nil
}

// directoryExists checks if a directory exists
func directoryExists(path string) (bool, error) {
	// Check if directory exists
	stat, err := os.Stat(path)
	if err != nil {
		if os.IsNotExist(err) {
			return false, nil
		}
		return false, err
	}
	if !stat.IsDir() {
		return false, fmt.Errorf("%s is not a directory", path)
	}
	return true, nil
}

// directoryIsWritable tests if a directory is writable by creating and removing a temporary file
func directoryIsWritable(path string) (bool, error) {
	testFile := filepath.Join(path, ".write-test")
	file, err := os.Create(testFile)
	if err != nil {
		return false, err
	}
	defer file.Close()
	defer os.Remove(testFile)
	return true, nil
}
