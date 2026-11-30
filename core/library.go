// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package core

import (
	"context"
	"errors"
	"sync/atomic"

	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/ranges"
)

// LibraryUpdate is what updating one series of the library did
type LibraryUpdate struct {
	// Dir is the folder the series saved into
	Dir string
	// FolderLanguage is the folder language the run used; Guessed when the
	// entry had none and the update guessed it (see GuessFolderLanguage)
	FolderLanguage string
	Guessed        bool
	// WriteErr is why the guess couldn't be written into the file; the
	// update still used it
	WriteErr error
	// Locked counts the chapters left out because they can't be read logged out
	Locked int
	// Saved, Existing and Failed count the files saved, the ones already
	// there and the failures: chapters, volumes or the bundle
	Saved, Existing, Failed int
}

// UpdateLibrary downloads what's missing of the series for the library:
// every chapter listed, the locked ones left out, with the settings it was
// opened with (the entry's, see library.File.Settings), after PrepareLibrary.
// skip is the settings' --skip-pages, from Validate.
func (s *Series) UpdateLibrary(ctx context.Context, skip []ranges.Range, write func(lang string) error, ev Events) (LibraryUpdate, error) {
	if ev == nil {
		ev = NoEvents{}
	}
	s, chapters, u := s.PrepareLibrary(write)
	if len(chapters) == 0 {
		return u, nil
	}

	c := &libraryCounter{Events: ev}
	rng := AllChaptersRange(chapters).String()
	_, err := s.Download(ctx, chapters, skip, rng, c)
	u.Saved, u.Existing, u.Failed = int(c.saved.Load()), int(c.existing.Load()), int(c.failed.Load())
	if s.settings.Bundle {
		switch {
		case errors.Is(err, ErrExists):
			u.Existing++
			err = nil
		case err == nil:
			u.Saved++
		}
	}
	if err != nil {
		u.Failed++
	}

	return u, err
}

// PrepareLibrary is the start of a library update, before anything is
// downloaded: the chapters to download (every chapter listed, the locked
// ones left out) and the series to download them with. With series folders
// on and no folder language given, the folder language is guessed once
// (GuessFolderLanguage) and passed to write, which writes it into the entry;
// a failed write is reported in WriteErr and the series goes on with the
// guess. A series with no chapter to download (every one locked) guesses
// nothing and writes nothing, as there's nothing to tell its language by
// yet: the guess waits for an update that has chapters. The series returned has its own copy of the settings, so the
// settings s was opened with keep what the file says.
func (s *Series) PrepareLibrary(write func(lang string) error) (*Series, grabber.Filterables, LibraryUpdate) {
	var u LibraryUpdate
	chapters, locked := SplitLocked(s.Chapters)
	u.Locked = len(locked)
	if s.settings.SeriesFolder && s.settings.FolderLanguage == "" && len(chapters) > 0 {
		u.FolderLanguage, u.Guessed = s.GuessFolderLanguage(chapters), true
		if write != nil {
			u.WriteErr = write(u.FolderLanguage)
		}
		settings := *s.settings
		settings.FolderLanguage = u.FolderLanguage
		s = s.WithSettings(&settings)
	} else {
		u.FolderLanguage = s.settings.FolderLanguage
	}
	u.Dir = s.Dir()

	return s, chapters, u
}

// libraryCounter passes every event on and counts the files saved, the ones
// already there and the failures
type libraryCounter struct {
	Events
	saved, existing, failed atomic.Int64
}

func (l *libraryCounter) FetchFailed(listed grabber.Filterable, err error) {
	l.failed.Add(1)
	l.Events.FetchFailed(listed, err)
}

func (l *libraryCounter) FilenameFailed(c *grabber.Chapter, err error) {
	l.failed.Add(1)
	l.Events.FilenameFailed(c, err)
}

func (l *libraryCounter) DownloadFailed(c *grabber.Chapter, err error) {
	l.failed.Add(1)
	l.Events.DownloadFailed(c, err)
}

func (l *libraryCounter) Exists(listed grabber.Filterable, name string) {
	l.existing.Add(1)
	l.Events.Exists(listed, name)
}

func (l *libraryCounter) Packed(c *grabber.Chapter, name string, err error) {
	if err != nil {
		l.failed.Add(1)
	} else {
		l.saved.Add(1)
	}
	l.Events.Packed(c, name, err)
}

func (l *libraryCounter) VolumePacked(v *Volume, name string, err error) {
	switch {
	case errors.Is(err, ErrExists):
		l.existing.Add(1)
	case errors.Is(err, ErrSkippedVolume):
	case err != nil:
		l.failed.Add(1)
	default:
		l.saved.Add(1)
	}
	l.Events.VolumePacked(v, name, err)
}
