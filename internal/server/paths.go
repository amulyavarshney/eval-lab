package server

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// allowedPathRoots are the only directories the HTTP API may read from.
var allowedPathRoots = []string{
	"testdata",
	".eval",
}

func safeReadPath(p string) (string, error) {
	if p == "" {
		return "", fmt.Errorf("path is required")
	}
	if filepath.IsAbs(p) {
		return "", fmt.Errorf("absolute paths are not allowed")
	}
	clean := filepath.Clean(p)
	if clean == "." || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("path escapes working directory")
	}
	cwd, err := os.Getwd()
	if err != nil {
		return "", err
	}
	abs := filepath.Join(cwd, clean)
	rel, err := filepath.Rel(cwd, abs)
	if err != nil || strings.HasPrefix(rel, "..") {
		return "", fmt.Errorf("path escapes working directory")
	}
	allowed := false
	for _, root := range allowedPathRoots {
		root = filepath.Clean(root)
		if rel == root || strings.HasPrefix(rel, root+string(os.PathSeparator)) {
			allowed = true
			break
		}
	}
	if !allowed {
		return "", fmt.Errorf("path must be under testdata/ or .eval/")
	}
	return abs, nil
}
