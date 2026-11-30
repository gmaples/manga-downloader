// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package cmd

import (
	"testing"

	"github.com/elboletaire/manga-downloader/library"
)

// series.yaml's keys are the download command's long flags, so a key means
// what its flag means
func TestLibraryKeysAreFlags(t *testing.T) {
	for _, k := range library.Keys() {
		f := rootCmd.Flags().Lookup(k)
		if f == nil {
			f = rootCmd.PersistentFlags().Lookup(k)
		}
		if f == nil {
			t.Errorf("series.yaml takes %q, which isn't a flag of the download command", k)
		}
	}
	if rootCmd.Flags().Lookup("folder-language") == nil {
		t.Error("no --folder-language flag")
	}
}
