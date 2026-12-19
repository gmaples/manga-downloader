// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestOpenFolderDir(t *testing.T) {
	root := t.TempDir()
	existing := filepath.Join(root, "Old Series [en]")
	if err := os.Mkdir(existing, 0o755); err != nil {
		t.Fatal(err)
	}
	missing := filepath.Join(root, "New Series")
	ran := filepath.Join(root, "Ran [ja]")

	tests := []struct {
		name        string
		destination string
		last        *Summary
		want        string
	}{
		{"nothing loaded", "", nil, root},
		{"series folders off", root, nil, root},
		{"series folder there already", existing, nil, existing},
		{"series folder not made yet", missing, nil, root},
		{"the last run wins", existing, &Summary{Dir: ran}, ran},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := openFolderDir(root, tt.destination, tt.last); got != tt.want {
				t.Errorf("openFolderDir = %q, want %q", got, tt.want)
			}
		})
	}
}
