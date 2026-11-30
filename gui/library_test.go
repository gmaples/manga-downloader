// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

import (
	"errors"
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
	waitUntil(t, "the library's updates", func() bool { return !c.LibraryStatus().Running && !c.Running() })
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(data)
}

// the first update saves every chapter into the series' folder, its rows
// and summary the Activity tab's run; the second saves nothing, and neither
// changes the file
func TestUpdateLibraryTwice(t *testing.T) {
	a, _, prefs := newTestApp(t, 2)
	out := t.TempDir()
	path := writeLibraryFile(t, prefs, out, "# mine\ndefaults:\n  output-dir: OUT\nseries:\n  - url: "+libraryURL+"\n")
	data := readFile(t, path)

	if err := a.LibraryUpdate(nil); err != nil {
		t.Fatal(err)
	}
	waitLibrary(t, a.ctrl)
	r := a.ctrl.LibraryResults()[key(libraryURL)]
	if r.Err != nil || r.Saved != 2 || r.Failed != 0 || r.Title != "Test Series" {
		t.Fatalf("first update = %+v", r)
	}
	if r.Dir != filepath.Join(out, "Test Series") {
		t.Errorf("saved into %s, want the series' folder in %s", r.Dir, out)
	}
	if entries, _ := os.ReadDir(r.Dir); len(entries) != 2 {
		t.Errorf("%d files in %s, want 2", len(entries), r.Dir)
	}
	if s := a.ctrl.Summary(); s == nil || s.Saved != 2 || s.Dir != r.Dir || len(a.ctrl.Jobs()) != 2 {
		t.Errorf("the Activity tab's run = %+v, %d rows", s, len(a.ctrl.Jobs()))
	}

	if err := a.LibraryUpdate([]LibraryRefDTO{{At: 0, Key: key(libraryURL)}}); err != nil {
		t.Fatal(err)
	}
	waitLibrary(t, a.ctrl)
	if r := a.ctrl.LibraryResults()[key(libraryURL)]; r.Saved != 0 || r.Existing != 2 {
		t.Errorf("second update = %+v", r)
	}
	if again := readFile(t, path); again != data {
		t.Errorf("an update changed the file:\n%s", again)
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

// the list holds the window's run from start to end: a load or a download
// of its own waits, as during any run; and an update waits for the window's
// own download
func TestUpdateLibraryHoldsTheRun(t *testing.T) {
	gate := make(chan struct{})
	c, site, _ := newTestController(t, false, gate, chapters(1, 1)...)
	prefs := filepath.Join(t.TempDir(), "gui.json")
	path := writeLibraryFile(t, prefs, t.TempDir(), "defaults:\n  output-dir: OUT\nseries:\n  - url: "+libraryURL+"\n  - url: "+libraryURL+"/b\n")
	f, err := library.Read(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := c.UpdateLibrary(libraryJobs(path, c.Settings(), f, []library.Ref{f.RefOf(0), f.RefOf(1)})); err != nil {
		t.Fatal(err)
	}
	<-site.entered
	if !c.Running() {
		t.Error("the window's run isn't held while a series updates")
	}
	if err := c.Load(libraryURL); !errors.Is(err, errBusy) {
		t.Errorf("Load during the update = %v, want errBusy", err)
	}
	if err := c.Start(); !errors.Is(err, errBusy) {
		t.Errorf("Start during the update = %v, want errBusy", err)
	}
	// Update all again while it runs adds nothing twice
	if err := c.UpdateLibrary(libraryJobs(path, c.Settings(), f, []library.Ref{f.RefOf(0), f.RefOf(1)})); err != nil {
		t.Fatal(err)
	}
	if st := c.LibraryStatus(); st.Current != key(libraryURL) || len(st.Queued) != 1 {
		t.Errorf("status after a second Update all = %+v", st)
	}
	close(gate)
	waitLibrary(t, c)
	// the fake site serves the same series at both urls, so the second
	// finds the first one's file
	results := c.LibraryResults()
	if len(results) != 2 || results[key(libraryURL)].Saved != 1 || results[key(libraryURL+"/b")].Existing != 1 {
		t.Errorf("results = %+v", results)
	}

	// the window's own download refuses an update until it ends
	if err := c.Load(libraryURL); err != nil {
		t.Fatal(err)
	}
	if err := c.SetAll(true); err != nil {
		t.Fatal(err)
	}
	gate = make(chan struct{})
	site.gate = gate
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	<-site.entered
	if err := c.UpdateLibrary(libraryJobs(path, c.Settings(), f, []library.Ref{f.RefOf(0)})); !errors.Is(err, errBusy) {
		t.Errorf("an update during a download = %v, want errBusy", err)
	}
	close(gate)
	waitFinished(t, c)
}

// Stop ends the series updating and starts none of the ones waiting, and so
// does the Activity tab's Cancel
func TestStopLibrary(t *testing.T) {
	for _, stop := range []struct {
		name string
		fn   func(*Controller)
	}{{"StopLibrary", (*Controller).StopLibrary}, {"Cancel", (*Controller).Cancel}} {
		t.Run(stop.name, func(t *testing.T) {
			gate := make(chan struct{})
			c, site, _ := newTestController(t, false, gate, chapters(1, 1)...)
			prefs := filepath.Join(t.TempDir(), "gui.json")
			out := t.TempDir()
			path := writeLibraryFile(t, prefs, out, "defaults:\n  output-dir: OUT\nseries:\n  - url: "+libraryURL+"\n  - url: "+libraryURL+"/b\n")

			f, err := library.Read(path)
			if err != nil {
				t.Fatal(err)
			}
			if err := c.UpdateLibrary(libraryJobs(path, c.Settings(), f, []library.Ref{f.RefOf(0), f.RefOf(1)})); err != nil {
				t.Fatal(err)
			}
			<-site.entered
			if st := c.LibraryStatus(); !st.Running || st.Current != key(libraryURL) || len(st.Queued) != 1 {
				t.Fatalf("status while updating = %+v", st)
			}
			stop.fn(c)
			close(gate)
			waitLibrary(t, c)
			results := c.LibraryResults()
			if r := results[key(libraryURL)]; !r.Cancelled {
				t.Errorf("the series stopped = %+v", r)
			}
			if _, ok := results[key(libraryURL+"/b")]; ok {
				t.Error("a waiting series started after the stop")
			}
		})
	}
}

// the app's options are the base, without the loaded series' own choices,
// and a library with no output-dir saves into Manga Downloader in the
// output folder
func TestLibraryBase(t *testing.T) {
	s := libraryBase(grabber.Settings{OutputDir: "J:/Manga", Format: "pdf", Language: "es", Scanlator: "x", Volumes: "auto", Bundle: true, SkipPages: "2"})
	if s.OutputDir != filepath.Join("J:/Manga", LibraryFolder) || s.Format != "pdf" || s.Language != "" || s.Scanlator != "" || s.Volumes != "" || s.Bundle || s.SkipPages != "" {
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
	if !lib.Exists || len(lib.Entries) != 1 || lib.Entries[0].URL != libraryURL || lib.Entries[0].Folder != lib.OutputDir {
		t.Fatalf("after Add = %+v", lib)
	}
	if err := a.LibraryAdd(); err == nil {
		t.Error("the series was added twice")
	}

	if err := a.LibrarySet(0, key(libraryURL), map[string]string{"format": "epub"}); err != nil {
		t.Fatal(err)
	}
	if e := a.Library().Entries[0]; e.Options["format"] != "epub" {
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

// the URL field at the end of the list adds a series that isn't loaded,
// with no options; what isn't a web address is refused
func TestLibraryAddURL(t *testing.T) {
	a, _, prefs := newTestApp(t, 1)
	if err := a.LibraryAddURL("  " + libraryURL + "  "); err != nil {
		t.Fatal(err)
	}
	if got, want := readFile(t, library.Path(prefs)), "series:\n  - url: "+libraryURL+"\n"; got != want {
		t.Errorf("file = %q, want %q", got, want)
	}
	if err := a.LibraryAddURL(libraryURL); err == nil {
		t.Error("the url was added twice")
	}
	for _, bad := range []string{"", "one piece", "example.com/manga/x"} {
		if err := a.LibraryAddURL(bad); messageOf(err) == nil || messageOf(err).Key != "errors.libraryNotURL" {
			t.Errorf("LibraryAddURL(%q) = %v, want errors.libraryNotURL", bad, err)
		}
	}
	if lib := a.Library(); len(lib.Entries) != 1 {
		t.Errorf("entries = %+v", lib.Entries)
	}
}

// after an update the row names the series and the folder it saved into
func TestLibraryTabAfterAnUpdate(t *testing.T) {
	a, _, prefs := newTestApp(t, 1)
	out := t.TempDir()
	writeLibraryFile(t, prefs, out, "defaults:\n  output-dir: OUT\nseries:\n  - url: "+libraryURL+"\n")
	if err := a.LibraryUpdate(nil); err != nil {
		t.Fatal(err)
	}
	waitLibrary(t, a.ctrl)
	e := a.Library().Entries[0]
	if e.Title != "Test Series" || e.Folder != filepath.Join(out, "Test Series") || e.Result == nil || e.Result.Saved != 1 {
		t.Errorf("entry after the update = %+v", e)
	}
	if st := a.State().Library; st.Running || st.Queued != 0 {
		t.Errorf("state after the update = %+v", st)
	}
}

// Save of the edit form changes only the keys the user changed: a value
// written by hand while the form was open stays
func TestLibrarySetKeepsWhatWasWrittenMeanwhile(t *testing.T) {
	a, _, prefs := newTestApp(t, 1)
	path := writeLibraryFile(t, prefs, t.TempDir(), "series:\n  - url: "+libraryURL+"\n    format: pdf\n")
	// written by hand after the form opened
	if err := library.SetEntry(path, library.Ref{At: 0, Key: key(libraryURL)}, map[string]string{"scanlator": "Team"}); err != nil {
		t.Fatal(err)
	}
	if err := a.LibrarySet(0, key(libraryURL), map[string]string{"format": "cbz"}); err != nil {
		t.Fatal(err)
	}
	if got, want := readFile(t, path), "series:\n  - url: "+libraryURL+"\n    format: cbz\n    scanlator: Team\n"; got != want {
		t.Errorf("file = %q, want %q", got, want)
	}
}
