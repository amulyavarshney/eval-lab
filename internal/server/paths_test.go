package server

import (
	"os"
	"path/filepath"
	"testing"
)

func TestSafeReadPath(t *testing.T) {
	wd, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(wd, "..", "..")
	if err := os.Chdir(root); err != nil {
		t.Fatal(err)
	}
	defer func() { _ = os.Chdir(wd) }()
	_ = os.MkdirAll("testdata/suites", 0o755)

	tests := []struct {
		name    string
		path    string
		wantErr bool
	}{
		{name: "empty", path: "", wantErr: true},
		{name: "absolute", path: "/etc/passwd", wantErr: true},
		{name: "parent escape", path: "../go.mod", wantErr: true},
		{name: "allowed suite", path: "testdata/suites/single_turn.yaml", wantErr: false},
		{name: "allowed eval store", path: ".eval/results/latest.json", wantErr: false},
		{name: "disallowed cmd", path: "cmd/eval/main.go", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := safeReadPath(tt.path)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error for %q, got %q", tt.path, got)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for %q: %v", tt.path, err)
			}
			if got == "" {
				t.Fatal("expected non-empty resolved path")
			}
		})
	}
}
