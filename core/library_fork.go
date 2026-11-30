// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package core

import "github.com/elboletaire/manga-downloader/grabber"

// LibraryGuess is the folder language a library update used, a fork-only
// part of LibraryUpdate: Guessed when the entry had none and the update
// guessed it (see GuessFolderLanguage)
type LibraryGuess struct {
	FolderLanguage string
	Guessed        bool
	// WriteErr is why the guess couldn't be written into the file; the
	// update still used it
	WriteErr error
}

// guessLibraryFolder is the fork's step of PrepareLibrary: with series
// folders on and no folder language given, the folder language is guessed
// once (GuessFolderLanguage) and passed to write, which writes it into the
// entry; a failed write is reported in WriteErr and the series goes on with
// the guess. A series with no chapter to download (every one locked)
// guesses nothing and writes nothing, as there's nothing to tell its
// language by yet: the guess waits for an update that has chapters. The
// series returned after a guess has its own copy of the settings, so the
// settings s was opened with keep what the file says.
func (s *Series) guessLibraryFolder(chapters grabber.Filterables, write func(lang string) error) (*Series, LibraryGuess) {
	g := LibraryGuess{FolderLanguage: s.settings.FolderLanguage}
	if !s.settings.SeriesFolder || s.settings.FolderLanguage != "" || len(chapters) == 0 {
		return s, g
	}
	g.FolderLanguage, g.Guessed = s.GuessFolderLanguage(chapters), true
	if write != nil {
		g.WriteErr = write(g.FolderLanguage)
	}
	settings := *s.settings
	settings.FolderLanguage = g.FolderLanguage

	return s.WithSettings(&settings), g
}
