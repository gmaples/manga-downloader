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

// key is the Key of an entry of url with no language of its own
func key(url string) string { return library.EntryKey(url, "") }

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
	r := a.ctrl.LibraryResults()[key(libraryURL)]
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

	if err := a.LibraryUpdate([]LibraryRefDTO{{At: 0, Key: key(libraryURL)}}); err != nil {
		t.Fatal(err)
	}
	waitLibrary(t, a.ctrl)
	if r := a.ctrl.LibraryResults()[key(libraryURL)]; r.Saved != 0 || r.Existing != 2 {
		t.Errorf("second update = %+v", r)
	}
	if again, _ := os.ReadFile(path); string(again) != string(data) {
		t.Errorf("the second update changed the file:\n%s", again)
	}
}

// a series that fails is reported and the next one goes on, a typo in an
// entry failing that entry alone
func TestUpdateLibraryGoesOnAfterAFailure(t *testing.T) {
	a, _, prefs := newTestApp(t, 1)
	out := t.TempDir()
	writeLibraryFile(t, prefs, out, "defaults:\n  output-dir: OUT\nseries:\n  - url: https://nowhere.example/x\n  - url: "+libraryURL+"\n    format: nope\n  - url: "+libraryURL+"/typo\n    formt: cbz\n  - url: "+libraryURL+"/b\n")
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
	if r := results[key("https://nowhere.example/x")]; r.Err == nil || r.Err.Key != "errors.siteUnknown" {
		t.Errorf("unknown site = %+v", r)
	}
	if r := results[key(libraryURL)]; r.Err == nil || !strings.Contains(r.Err.Text, `format "nope"`) {
		t.Errorf("bad format = %+v", r)
	}
	if r := results[key(libraryURL+"/typo")]; r.Err == nil || !strings.Contains(r.Err.Text, `unknown key "formt"`) || r.Err.Key != "errors.library.unknownKey" {
		t.Errorf("a typo = %+v", r)
	}
	if r := results[key(libraryURL+"/b")]; r.Err != nil || r.Saved != 1 {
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

	f, err := library.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	c.UpdateLibrary(libraryJobs(path, c.Settings(), f, []library.Ref{f.RefOf(0), f.RefOf(1)}))
	<-site.entered
	if st := c.LibraryStatus(); !st.Running || st.Current != key(libraryURL) || len(st.Queued) != 1 {
		t.Fatalf("status while updating = %+v", st)
	}
	c.StopLibrary()
	close(gate)
	waitLibrary(t, c)
	results := c.LibraryResults()
	if r := results[key(libraryURL)]; !r.Cancelled {
		t.Errorf("the series stopped = %+v", r)
	}
	if _, ok := results[key(libraryURL+"/b")]; ok {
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

	if err := a.LibrarySet(0, key(libraryURL), map[string]string{"format": "epub", "folder-language": "ja"}); err != nil {
		t.Fatal(err)
	}
	e := a.Library().Entries[0]
	if e.Options["format"] != "epub" || !strings.HasSuffix(e.Folder, "Test Series [ja]") {
		t.Errorf("after the edit = %+v", e)
	}
	if err := a.LibrarySet(0, key(libraryURL), map[string]string{"format": "nope"}); err != nil {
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

	if err := a.LibraryRemove(0, key(libraryURL)); err != nil {
		t.Fatal(err)
	}
	if lib := a.Library(); len(lib.Entries) != 1 {
		t.Errorf("after Remove = %+v", lib.Entries)
	}

	// a typo is that entry's problem, in the window's language; the others work
	if err := os.WriteFile(path, []byte("series:\n  - url: x\n    fromat: cbz\n  - url: y\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	lib = a.Library()
	if lib.Error != "" || len(lib.Entries) != 2 || !strings.Contains(lib.Entries[0].Problem, "fromat") || lib.Entries[1].Problem != "" {
		t.Fatalf("a typo = %+v", lib)
	}
	if m := lib.Entries[0].ProblemMsg; m == nil || m.Key != "errors.library.unknownKey" || m.Args["key"] != "fromat" || m.Args["line"] != 3 {
		t.Errorf("the typo's message = %+v", m)
	}
	// the form shows the typo, and emptying it takes it out
	if lib.Entries[0].Options["fromat"] != "cbz" {
		t.Errorf("the typo isn't among the options: %+v", lib.Entries[0].Options)
	}
	if err := a.LibrarySet(0, key("x"), map[string]string{"fromat": ""}); err != nil {
		t.Fatal(err)
	}
	if e := a.Library().Entries[0]; e.Problem != "" || len(e.Options) != 0 {
		t.Errorf("after taking the typo out = %+v", e)
	}
	// a file that doesn't read is the tab's error
	if err := os.WriteFile(path, []byte("series:\n  - url: x\n    format: [cbz\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	if lib := a.Library(); lib.Error == "" || len(lib.Entries) != 0 {
		t.Errorf("a broken file = %+v", lib)
	}
}

// Save of the edit form changes only the keys the user changed: a value an
// update wrote while the form was open stays
func TestLibrarySetKeepsWhatWasWrittenMeanwhile(t *testing.T) {
	a, _, prefs := newTestApp(t, 1)
	path := writeLibraryFile(t, prefs, t.TempDir(), "series:\n  - url: "+libraryURL+"\n    format: pdf\n")
	// written by an update, or by hand, after the form opened
	if _, err := library.WriteFolderLanguage(path, library.Ref{At: 0, Key: key(libraryURL)}, "en"); err != nil {
		t.Fatal(err)
	}
	if err := a.LibrarySet(0, key(libraryURL), map[string]string{"format": "cbz"}); err != nil {
		t.Fatal(err)
	}
	if got, want := readFile(t, path), "series:\n  - url: "+libraryURL+"\n    format: cbz\n    folder-language: en\n"; got != want {
		t.Errorf("file = %q, want %q", got, want)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// Restart of a library update's group goes through the library: the series
// downloads again with its entry's settings into its own folder, not with
// the window's into the output folder
func TestRestartOfALibraryGroup(t *testing.T) {
	a, _, prefs := newTestApp(t, 2)
	appOut := t.TempDir()
	a.ctrl.mu.Lock()
	a.ctrl.settings.OutputDir = appOut
	a.ctrl.mu.Unlock()
	writeLibraryFile(t, prefs, appOut, "series:\n  - url: "+libraryURL+"\n    format: cbz\n")
	if err := a.LibraryUpdate(nil); err != nil {
		t.Fatal(err)
	}
	waitLibrary(t, a.ctrl)
	r := a.ctrl.LibraryResults()[key(libraryURL)]
	if r.Err != nil || r.Saved != 2 || filepath.Dir(filepath.Dir(r.Dir)) != appOut || filepath.Base(filepath.Dir(r.Dir)) != LibraryFolder {
		t.Fatalf("update = %+v", r)
	}
	files, _ := os.ReadDir(r.Dir)
	if len(files) != 2 {
		t.Fatalf("%d files in %s", len(files), r.Dir)
	}
	gone := filepath.Join(r.Dir, files[0].Name())
	if err := os.Remove(gone); err != nil {
		t.Fatal(err)
	}

	if err := a.Restart(lastGroup(a.ctrl).ID, ""); err != nil {
		t.Fatal(err)
	}
	waitLibrary(t, a.ctrl)
	if _, err := os.Stat(gone); err != nil {
		t.Errorf("the restart didn't save %s again: %v", gone, err)
	}
	if r := a.ctrl.LibraryResults()[key(libraryURL)]; r.Saved != 1 || r.Existing != 1 {
		t.Errorf("restart's update = %+v", r)
	}
	root, _ := os.ReadDir(appOut)
	for _, e := range root {
		if !e.IsDir() && strings.HasSuffix(e.Name(), ".cbz") {
			t.Errorf("the restart saved %s into the output folder", e.Name())
		}
	}
}

// a library update's series is written to history.txt as one, and the next
// launch doesn't ready it for Download with the window's options
func TestLibraryGroupIsNotResumed(t *testing.T) {
	entries := parseHistory(strings.NewReader(string(formatHistory([]SessionEntry{
		{Title: "Lib", URL: "https://a", Open: true, Library: true, Chapters: []SessionChapter{{Label: "Chapter 1"}}},
		{Title: "Mine", URL: "https://b", Open: true, Chapters: []SessionChapter{{Label: "Chapter 1"}}},
	}))))
	if len(entries) != 2 || !entries[0].Library || entries[1].Library {
		t.Fatalf("history read back = %+v", entries)
	}
	c, _, _ := newTestController(t, false, nil, chapters(1, 1)...)
	c.mu.Lock()
	c.groups = nil
	c.history = entries
	c.restoreLocked()
	c.mu.Unlock()
	id := c.ResumeCandidate()
	var url string
	for _, g := range c.Groups() {
		if g.ID == id {
			url = g.URL
		}
	}
	if url != "https://b" {
		t.Errorf("the launch readies %q, want the window's own series https://b", url)
	}
}

// the library's jobs pace by the files of the app's output folder, where the
// one-offs read them, wherever the series save
func TestLibraryJobsPaceByTheAppsFiles(t *testing.T) {
	f, err := library.Parse([]byte("series:\n  - url: https://a\n"))
	if err != nil {
		t.Fatal(err)
	}
	jobs := libraryJobs("series.yaml", grabber.Settings{OutputDir: "J:/Manga"}, f, []library.Ref{f.RefOf(0)})
	if len(jobs) != 1 || jobs[0].limits != "J:/Manga" || jobs[0].base.OutputDir != filepath.Join("J:/Manga", LibraryFolder) {
		t.Errorf("jobs = %+v", jobs)
	}
}

// Restart of a library update's group while it still runs queues the
// series again behind the update
func TestRestartOfARunningLibraryGroup(t *testing.T) {
	gate := make(chan struct{})
	c, site, _ := newTestController(t, false, gate, chapters(1, 1)...)
	prefs := filepath.Join(t.TempDir(), "gui.json")
	path := writeLibraryFile(t, prefs, t.TempDir(), "defaults:\n  output-dir: OUT\nseries:\n  - url: "+libraryURL+"\n")
	f, err := library.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	c.UpdateLibrary(libraryJobs(path, c.Settings(), f, []library.Ref{f.RefOf(0)}))
	<-site.entered
	waitUntil(t, "the update's group", func() bool { return lastGroup(c).Running })
	if ok, err := c.RestartLibrary(lastGroup(c).ID, path); !ok || err != nil {
		t.Fatalf("RestartLibrary = %v, %v", ok, err)
	}
	if st := c.LibraryStatus(); st.Current != key(libraryURL) || len(st.Queued) != 1 {
		t.Errorf("status after the restart = %+v, want the series queued again", st)
	}
	close(gate)
	waitLibrary(t, c)
	if r := c.LibraryResults()[key(libraryURL)]; r.Err != nil || r.Existing != 1 {
		t.Errorf("the queued update = %+v, want the chapter already there", r)
	}
}
