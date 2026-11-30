// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package core

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/packer"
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

// DownloadLibrary hands on Download's own result, so a renderer can show a
// bundle already there as skipped, and still counts it as existing
func TestDownloadLibraryBundleAlreadyThere(t *testing.T) {
	series, site, _ := librarySeries(t, fakeChapter{number: 1, pages: 1})
	site.Settings.Bundle = true
	if _, err := series.UpdateLibrary(context.Background(), nil, nil, &recorder{}); err != nil {
		t.Fatal(err)
	}
	prepared, chapters, u := series.PrepareLibrary(nil)
	file, err := prepared.DownloadLibrary(context.Background(), chapters, nil, &u, &recorder{})
	if !errors.Is(err, ErrExists) || file == "" || u.Existing != 1 || u.Failed != 0 || u.Saved != 0 {
		t.Errorf("DownloadLibrary = %q, %v; update %+v, want ErrExists counted as existing", file, err, u)
	}
}

// a second series of the same title in another language gets a folder of
// its own, tagged with its language, instead of the first one's
func TestUpdateLibrarySecondLanguageGetsItsOwnFolder(t *testing.T) {
	series, _, root := librarySeries(t, fakeChapter{number: 1, pages: 1})
	for _, c := range series.Chapters {
		c.(*grabber.Chapter).Language = "en"
	}
	if err := os.Mkdir(filepath.Join(root, "Test Series [es]"), 0o755); err != nil {
		t.Fatal(err)
	}
	var written []string
	u, err := series.UpdateLibrary(context.Background(), nil, func(lang string) error {
		written = append(written, lang)
		return nil
	}, &recorder{})
	want := filepath.Join(root, "Test Series [en]")
	if err != nil || u.FolderLanguage != "en" || u.Dir != want || u.Saved != 1 || len(written) != 1 || written[0] != "en" {
		t.Errorf("update = %+v, %v, written %q; want en into %s", u, err, written, want)
	}
	if entries, _ := os.ReadDir(filepath.Join(root, "Test Series [es]")); len(entries) != 0 {
		t.Errorf("the Spanish folder got %d files", len(entries))
	}
}

// a series with every chapter locked guesses nothing and writes nothing
func TestUpdateLibraryAllLockedGuessesNothing(t *testing.T) {
	series, _, _ := librarySeries(t, fakeChapter{number: 1, pages: 1}, fakeChapter{number: 2, pages: 1})
	for _, c := range series.Chapters {
		c.(*grabber.Chapter).Locked = true
	}
	u, err := series.UpdateLibrary(context.Background(), nil, func(string) error {
		t.Error("wrote a folder language with no chapter to tell it by")
		return nil
	}, &recorder{})
	if err != nil || u.Guessed || u.FolderLanguage != "" || u.Locked != 2 || u.Saved != 0 {
		t.Errorf("update = %+v, %v", u, err)
	}
}

// an untagged folder that already holds the series' files is kept, even
// for a known language, so a series saved there before isn't saved again
func TestUpdateLibraryKeepsAnUntaggedFolderWithItsFiles(t *testing.T) {
	series, site, root := librarySeries(t, fakeChapter{number: 1, pages: 1}, fakeChapter{number: 2, pages: 1})
	for _, c := range series.Chapters {
		c.(*grabber.Chapter).Language = "en"
	}
	plain := filepath.Join(root, "Test Series")
	if err := os.Mkdir(plain, 0o755); err != nil {
		t.Fatal(err)
	}
	name, err := packer.ChapterName(series.Title, site.GetFilenameTemplate(), site.GetFormat(), grabber.ChapterOf(series.Chapters[0]))
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(plain, name), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	u, err := series.UpdateLibrary(context.Background(), nil, nil, &recorder{})
	if err != nil || u.FolderLanguage != FolderLanguageNone || u.Dir != plain || u.Saved != 1 || u.Existing != 1 {
		t.Errorf("update = %+v, %v; want the untagged folder, 1 saved and 1 there", u, err)
	}
}

// the same title in two languages, one after the other in one root with
// dedupe on: each saves every chapter into its own folder, and neither
// takes the other's files for its own
func TestUpdateLibraryTwoLanguagesWithDedupe(t *testing.T) {
	series, site, root := librarySeries(t, fakeChapter{number: 1, pages: 1}, fakeChapter{number: 2, pages: 1})
	site.Settings.Dedupe = true
	for _, lang := range []string{"uk", "en"} {
		for _, c := range series.Chapters {
			c.(*grabber.Chapter).Language = lang
		}
		u, err := series.UpdateLibrary(context.Background(), nil, nil, &recorder{})
		want := filepath.Join(root, "Test Series ["+lang+"]")
		if err != nil || u.Dir != want || u.Saved != 2 || u.Existing != 0 {
			t.Errorf("%s update = %+v, %v; want 2 saved into %s", lang, u, err, want)
		}
	}
}
