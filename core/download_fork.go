// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package core

// Fork-only: the Events the fork adds (the copies sharing the work and the
// dedupe) and the dedupe's hooks in Download, moved out of download.go so
// that file keeps upstream's shape.

import (
	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/notice"
	"github.com/elboletaire/manga-downloader/packer"
)

// forkEvents are the fork's methods of Events
type forkEvents interface {
	// Waiting is a chapter waiting for another copy of the program, which is
	// downloading the same file into the same folder (see ClaimSuffix). It's
	// followed by Exists when that copy saved it (with SkipExisting), or by
	// the chapter's download.
	Waiting(c *grabber.Chapter, name string)
	// Correlating reports each step of the correlation of the output folder
	// as it goes (see Series.Correlate), before Correlated
	Correlating(p CorrelateProgress)
	// Correlated reports what the correlation of the output folder found and
	// did, once, before any chapter is fetched: with SkipExisting, when the
	// chapters are packed one file each (not bundle, not volumes). A chapter
	// whose number is in r.Have, or that another release of its number in
	// this download covers, then gets Exists without being fetched.
	Correlated(r *Correlation)
	// ConfirmPermanent asks whether to delete n duplicate files (bytes in
	// all) in dir for good, as dir's drive has no Recycle Bin. It blocks
	// until answered; false keeps them.
	ConfirmPermanent(dir string, n int, bytes int64) bool
}

func (NoEvents) Waiting(*grabber.Chapter, string)         {}
func (NoEvents) Correlating(CorrelateProgress)            {}
func (NoEvents) Correlated(*Correlation)                  {}
func (NoEvents) ConfirmPermanent(string, int, int64) bool { return false }

// correlateFor runs the dedupe before Download fetches anything: the
// folder's duplicates go and the chapter numbers it holds aren't downloaded
// again (see Correlate). have are the numbers the folder holds and taking
// the numbers this download takes, by the name of the release that takes
// them; both are nil when the dedupe doesn't run.
func (s *Series) correlateFor(outDir string, skipExisting, bundle, volumes bool, format string, ev Events) (have, taking map[string]string) {
	if s.settings.Dedupe && skipExisting && !bundle && !volumes && format != packer.FormatRaw {
		dir := outDir
		if dir == "" {
			dir = "."
		}
		r, err := s.Correlate(dir, ev)
		if err != nil {
			notice.Warn("looking for duplicates in %s: %s", dir, err)
		}
		ev.Correlated(r)
		have, taking = r.Have, map[string]string{}
	}

	return have, taking
}

// alreadyHave is the file a chapter Download would pack on its own is
// already in, from the dedupe: the folder's copy of its number, or the
// release of its number this download takes. Otherwise the chapter takes its
// number. It's false when the dedupe doesn't run (have is nil).
func (s *Series) alreadyHave(have, taking map[string]string, format string, chap grabber.Filterable) (string, bool) {
	if have == nil {
		return "", false
	}
	num := numberOf(chap)
	if file, ok := have[num]; ok {
		return file, true
	}
	if file, ok := taking[num]; ok {
		return file, true
	}
	name, _ := packer.ChapterName(s.Title, s.Site.GetFilenameTemplate(), format, grabber.ChapterOf(chap))
	taking[num] = name
	return "", false
}
