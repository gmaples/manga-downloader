// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package core

import (
	"path/filepath"

	"github.com/elboletaire/manga-downloader/packer"
)

// taggedSeriesDir is the fork's old series folder, "Title [lang]" inside root
// (packer.SanitizeDirname, shortened so the whole name fits
// packer.MaxNameBytes). The app now takes elboletaire's --series-folder
// (Series.Dir); the tests that download into a folder of their own still
// name it this way.
func taggedSeriesDir(root, title, lang string) string {
	suffix := ""
	if lang != "" {
		suffix = " [" + lang + "]"
	}
	name := packer.SanitizeDirname(title, packer.MaxNameBytes-len(suffix)) + suffix

	return filepath.Join(root, name)
}
