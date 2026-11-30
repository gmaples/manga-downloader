// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/elboletaire/manga-downloader/grabber"
)

// librarySeries is the fake series with its chapters listed, saving into
// series folders as a library run does
func librarySeries(t *testing.T, chapters ...fakeChapter) (*Series, *fakeSite, string) {
	t.Helper()
	site := newFakeSite(t, chapters...)
	series, root := newSeries(t, site, false)
	series.Chapters = listed(site)
	site.Settings.SeriesFolder, site.Settings.SkipExisting = true, true
	return series, site, root
}

// the first update guesses the folder language once and hands it to write;
// the second, with it written, downloads nothing new and guesses nothing
func TestUpdateLibraryGuessesOnceThenSkips(t *testing.T) {
	series, site, root := librarySeries(t, fakeChapter{number: 1, pages: 1}, fakeChapter{number: 2, pages: 2})
	// the listing says its chapters are Russian
	for _, c := range series.Chapters {
		c.(*grabber.Chapter).Language = "ru"
	}
	var written []string
	write := func(lang string) error {
		written = append(written, lang)
		return nil
	}

	u, err := series.UpdateLibrary(context.Background(), nil, write, &recorder{})
	if err != nil {
		t.Fatal(err)
	}
	want := filepath.Join(root, "Test Series [ru]")
	if !u.Guessed || u.FolderLanguage != "ru" || u.Dir != want || u.Saved != 2 || u.Existing != 0 || u.Failed != 0 {
		t.Errorf("first update = %+v", u)
	}
	if len(written) != 1 || written[0] != "ru" {
		t.Errorf("written %q, want [ru]", written)
	}
	if site.Settings.FolderLanguage != "" {
		t.Errorf("the caller's settings got folder language %q", site.Settings.FolderLanguage)
	}
	if entries, _ := os.ReadDir(want); len(entries) != 2 {
		t.Errorf("%s holds %d files, want 2", want, len(entries))
	}

	site.Settings.FolderLanguage = "ru"
	u, err = series.UpdateLibrary(context.Background(), nil, write, &recorder{})
	if err != nil {
		t.Fatal(err)
	}
	if u.Guessed || u.Dir != want || u.Saved != 0 || u.Existing != 2 || len(written) != 1 {
		t.Errorf("second update = %+v, written %q", u, written)
	}
}

// a written folder language is used as it is, whatever the guess would say
func TestUpdateLibraryUsesTheWrittenLanguage(t *testing.T) {
	series, site, root := librarySeries(t, fakeChapter{number: 1, pages: 1})
	site.Settings.FolderLanguage = "uk"
	u, err := series.UpdateLibrary(context.Background(), nil, func(string) error {
		t.Error("wrote a folder language the entry already has")
		return nil
	}, &recorder{})
	if err != nil || u.Guessed || u.Dir != filepath.Join(root, "Test Series [uk]") || u.Saved != 1 {
		t.Errorf("update = %+v, %v", u, err)
	}
}

// with series folders off nothing is guessed, and the files go to the root
func TestUpdateLibraryWithoutSeriesFolders(t *testing.T) {
	series, site, root := librarySeries(t, fakeChapter{number: 1, pages: 1})
	site.Settings.SeriesFolder = false
	u, err := series.UpdateLibrary(context.Background(), nil, nil, &recorder{})
	if err != nil || u.Guessed || u.Dir != root || u.Saved != 1 {
		t.Errorf("update = %+v, %v", u, err)
	}
}

// a guess that can't be written is reported, and the run still uses it
func TestUpdateLibraryGoesOnWhenTheWriteFails(t *testing.T) {
	series, _, root := librarySeries(t, fakeChapter{number: 1, pages: 1})
	boom := errors.New("read-only")
	u, err := series.UpdateLibrary(context.Background(), nil, func(string) error { return boom }, &recorder{})
	if err != nil || !errors.Is(u.WriteErr, boom) || u.FolderLanguage != FolderLanguageNone || u.Dir != filepath.Join(root, "Test Series") || u.Saved != 1 {
		t.Errorf("update = %+v, %v", u, err)
	}
}

// a chapter that fails is counted, and the others are saved
func TestUpdateLibraryCountsFailures(t *testing.T) {
	series, _, _ := librarySeries(t, fakeChapter{number: 1, pages: 1}, fakeChapter{number: 2, pages: 2, fail: map[int]bool{1: true}})
	u, err := series.UpdateLibrary(context.Background(), nil, nil, &recorder{})
	if err != nil || u.Saved != 1 || u.Failed != 1 {
		t.Errorf("update = %+v, %v; want 1 saved, 1 failed", u, err)
	}
}

// a bundle counts as one file: saved, then already there
func TestUpdateLibraryBundle(t *testing.T) {
	series, site, _ := librarySeries(t, fakeChapter{number: 1, pages: 1}, fakeChapter{number: 2, pages: 1})
	site.Settings.Bundle = true
	u, err := series.UpdateLibrary(context.Background(), nil, nil, &recorder{})
	if err != nil || u.Saved != 1 || u.Failed != 0 {
		t.Errorf("first update = %+v, %v", u, err)
	}
	u, err = series.UpdateLibrary(context.Background(), nil, nil, &recorder{})
	if err != nil || u.Saved != 0 || u.Existing != 1 {
		t.Errorf("second update = %+v, %v", u, err)
	}
}
