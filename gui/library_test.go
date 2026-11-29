// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/library"
)

const libraryURL = "https://example.com/manga/test"

// writeLibraryFile writes content, with OUT the output folder, as the
// series.yaml next to prefs
func writeLibraryFile(t *testing.T, prefs, out, content string) string {
	t.Helper()
	path := library.Path(prefs)
	content = strings.ReplaceAll(content, "OUT", filepath.ToSlash(out))
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// waitLibrary waits for the library's updates to end
func waitLibrary(t *testing.T, c *Controller) {
	t.Helper()
	waitUntil(t, "the library's updates", func() bool { return !c.LibraryStatus().Running })
}

// the first update saves every chapter into the series' folder as a group of
// its own and writes the folder language once; the second saves nothing and
// leaves the file as it is
func TestUpdateLibraryTwice(t *testing.T) {
	a, _, prefs := newTestApp(t, 2)
	out := t.TempDir()
	path := writeLibraryFile(t, prefs, out, "# mine\ndefaults:\n  output-dir: OUT\nseries:\n  - url: "+libraryURL+"\n")

	if err := a.LibraryUpdate(nil); err != nil {
		t.Fatal(err)
	}
	waitLibrary(t, a.ctrl)
	r := a.ctrl.LibraryResults()[libraryURL]
	if r.Err != nil || r.Saved != 2 || r.Failed != 0 || r.Title != "Test Series" {
		t.Fatalf("first update = %+v", r)
	}
	data, _ := os.ReadFile(path)
	f, err := library.Parse(data)
	if err != nil || f.Series[0].FolderLanguage() == "" || !strings.HasPrefix(string(data), "# mine\n") {
		t.Fatalf("file after the first update (%v):\n%s", err, data)
	}
	if entries, _ := os.ReadDir(r.Dir); len(entries) != 2 || filepath.Dir(r.Dir) != out {
		t.Errorf("%d files in %s, want 2 in a folder of %s", len(entries), r.Dir, out)
	}
	if g := lastGroup(a.ctrl); g.Title != "Test Series" || g.URL != libraryURL || g.Summary == nil {
		t.Errorf("the update's group = %+v", g)
	}

	if err := a.LibraryUpdate([]string{libraryURL}); err != nil {
		t.Fatal(err)
	}
	waitLibrary(t, a.ctrl)
	if r := a.ctrl.LibraryResults()[libraryURL]; r.Saved != 0 || r.Existing != 2 {
		t.Errorf("second update = %+v", r)
	}
	if again, _ := os.ReadFile(path); string(again) != string(data) {
		t.Errorf("the second update changed the file:\n%s", again)
	}
}

// a series that fails is reported and the next one goes on
func TestUpdateLibraryGoesOnAfterAFailure(t *testing.T) {
	a, _, prefs := newTestApp(t, 1)
	out := t.TempDir()
	writeLibraryFile(t, prefs, out, "defaults:\n  output-dir: OUT\nseries:\n  - url: https://nowhere.example/x\n  - url: "+libraryURL+"\n    format: nope\n  - url: "+libraryURL+"/b\n")
	site := a.ctrl.identify
	a.ctrl.identify = func(url string, s *grabber.Settings) (grabber.Site, []error) {
		if strings.Contains(url, "nowhere") {
			return nil, nil
		}
		return site(url, s)
	}

	if err := a.LibraryUpdate(nil); err != nil {
		t.Fatal(err)
	}
	waitLibrary(t, a.ctrl)
	results := a.ctrl.LibraryResults()
	if r := results["https://nowhere.example/x"]; r.Err == nil || r.Err.Key != "errors.siteUnknown" {
		t.Errorf("unknown site = %+v", r)
	}
	if r := results[libraryURL]; r.Err == nil || !strings.Contains(r.Err.Text, `format "nope"`) {
		t.Errorf("bad format = %+v", r)
	}
	if r := results[libraryURL+"/b"]; r.Err != nil || r.Saved != 1 {
		t.Errorf("the last series = %+v", r)
	}
}

// Stop ends the series updating and starts none of the ones waiting
func TestStopLibrary(t *testing.T) {
	gate := make(chan struct{})
	c, site, _ := newTestController(t, false, gate, chapters(1, 1)...)
	prefs := filepath.Join(t.TempDir(), "gui.json")
	out := t.TempDir()
	path := writeLibraryFile(t, prefs, out, "defaults:\n  output-dir: OUT\nseries:\n  - url: "+libraryURL+"\n  - url: "+libraryURL+"/b\n")

	c.UpdateLibrary(path, libraryBase(c.Settings()), []string{libraryURL, libraryURL + "/b"})
	<-site.entered
	if st := c.LibraryStatus(); !st.Running || st.Current != libraryURL || len(st.Queued) != 1 {
		t.Fatalf("status while updating = %+v", st)
	}
	c.StopLibrary()
	close(gate)
	waitLibrary(t, c)
	results := c.LibraryResults()
	if r := results[libraryURL]; !r.Cancelled {
		t.Errorf("the series stopped = %+v", r)
	}
	if _, ok := results[libraryURL+"/b"]; ok {
		t.Error("a waiting series started after Stop")
	}
}

// the app's options are the base, without the loaded series' own choices,
// and a library with no output-dir saves into Manga Downloader in the
// output folder
func TestLibraryBase(t *testing.T) {
	s := libraryBase(grabber.Settings{OutputDir: "J:/Manga", Format: "pdf", Language: "es", Scanlator: "x", Volumes: "auto", Bundle: true, SkipPages: "2", FolderLanguage: "uk"})
	if s.OutputDir != filepath.Join("J:/Manga", LibraryFolder) || s.Format != "pdf" || s.Language != "" || s.Scanlator != "" || s.Volumes != "" || s.Bundle || s.SkipPages != "" || s.FolderLanguage != "" {
		t.Errorf("base = %+v", s)
	}
}

// the tab lists the file as it is now, adds the loaded series with its
// filters, edits and removes entries
func TestLibraryTab(t *testing.T) {
	a, _ := loadedApp(t, 1)
	if lib := a.Library(); lib.Exists || len(lib.Entries) != 0 || !strings.HasSuffix(lib.OutputDir, LibraryFolder) {
		t.Fatalf("no file = %+v", lib)
	}
	if err := a.LibraryAdd(); err != nil {
		t.Fatal(err)
	}
	lib := a.Library()
	if !lib.Exists || len(lib.Entries) != 1 || lib.Entries[0].URL != libraryURL || lib.Entries[0].Title != "Test Series" {
		t.Fatalf("after Add = %+v", lib)
	}
	if want := filepath.Join(lib.OutputDir, "Test Series"); lib.Entries[0].Folder != want {
		t.Errorf("folder %q, want %q", lib.Entries[0].Folder, want)
	}
	if err := a.LibraryAdd(); err == nil {
		t.Error("the series was added twice")
	}

	if err := a.LibrarySet(libraryURL, map[string]string{"format": "epub", "folder-language": "ja"}); err != nil {
		t.Fatal(err)
	}
	e := a.Library().Entries[0]
	if e.Options["format"] != "epub" || !strings.HasSuffix(e.Folder, "Test Series [ja]") {
		t.Errorf("after the edit = %+v", e)
	}
	if err := a.LibrarySet(libraryURL, map[string]string{"format": "nope"}); err != nil {
		t.Fatal(err)
	}
	if e := a.Library().Entries[0]; !strings.Contains(e.Problem, "nope") {
		t.Errorf("a bad format shows no problem: %+v", e)
	}

	// a hand edit shows at the next read
	path := library.Path(a.prefsPath)
	data, _ := os.ReadFile(path)
	if err := os.WriteFile(path, append(data, []byte("  - url: https://hand.example/x\n")...), 0o644); err != nil {
		t.Fatal(err)
	}
	if lib := a.Library(); len(lib.Entries) != 2 || lib.Entries[1].URL != "https://hand.example/x" {
		t.Errorf("after a hand edit = %+v", lib.Entries)
	}

	if err := a.LibraryRemove(libraryURL); err != nil {
		t.Fatal(err)
	}
	if lib := a.Library(); len(lib.Entries) != 1 {
		t.Errorf("after Remove = %+v", lib.Entries)
	}

	if err := os.WriteFile(path, []byte("series:\n  - url: x\n    fromat: cbz\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if lib := a.Library(); !strings.Contains(lib.Error, "fromat") {
		t.Errorf("a broken file = %+v", lib)
	}
}
