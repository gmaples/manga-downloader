// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

import (
	"errors"
	"os"
	"path/filepath"
	"sort"

	"github.com/elboletaire/manga-downloader/core"
	"github.com/elboletaire/manga-downloader/library"
)

// LibraryDTO is the Library tab: series.yaml's entries, read again on every
// call, so the file's hand edits show as soon as the tab asks
type LibraryDTO struct {
	// Path is the series.yaml next to gui.json, "" when there's no config
	// folder; Exists is set once there's a file there
	Path   string `json:"path"`
	Exists bool   `json:"exists"`
	// Error is why the file doesn't read, "" when it does
	Error string `json:"error"`
	// OutputDir is the folder an entry that names none saves into: the
	// defaults' output-dir, else LibraryFolder in the app's output folder
	OutputDir string            `json:"outputDir"`
	Entries   []LibraryEntryDTO `json:"entries"`
	// Keys are the keys an entry takes, in order
	Keys []string `json:"keys"`
	// Running is set while the updates run
	Running bool `json:"running"`
}

// LibraryEntryDTO is one series of the library
type LibraryEntryDTO struct {
	URL string `json:"url"`
	// Title is the series' title from its last update or the URL box's
	// history, "" when neither has it
	Title string `json:"title"`
	Line  int    `json:"line"`
	// Options are the entry's own keys, as written
	Options map[string]string `json:"options"`
	// Folder is where it saves: its series folder once the title is known,
	// else the folder that holds the series folders
	Folder string `json:"folder"`
	// Problem is why its settings don't work, "" when they do
	Problem string `json:"problem"`
	// State is "updating", "queued" or ""
	State  string            `json:"state"`
	Result *LibraryResultDTO `json:"result"`
}

// LibraryResultDTO is how a series' last update this session went
type LibraryResultDTO struct {
	Saved     int      `json:"saved"`
	Existing  int      `json:"existing"`
	Failed    int      `json:"failed"`
	Locked    int      `json:"locked"`
	Cancelled bool     `json:"cancelled"`
	Error     string   `json:"error"`
	ErrorMsg  *Message `json:"errorMsg,omitempty"`
}

// LibraryStatusDTO is the part of the window's state the Library tab follows:
// Gen changes whenever the updates do, for the tab to read itself again
type LibraryStatusDTO struct {
	Running bool   `json:"running"`
	Queued  int    `json:"queued"`
	Gen     uint64 `json:"gen"`
}

func libraryStatusDTO(st LibraryStatus) LibraryStatusDTO {
	n := len(st.Queued)
	if st.Current != "" {
		n++
	}

	return LibraryStatusDTO{Running: st.Running, Queued: n, Gen: st.Gen}
}

// libraryPath is the library's file, or an error when there's no config
// folder to keep it in
func (a *App) libraryPath() (string, error) {
	path := library.Path(a.prefsPath)
	if path == "" {
		return "", uiErr("errors.libraryNoFolder", nil, nil)
	}

	return path, nil
}

// Library reads series.yaml for the Library tab
func (a *App) Library() LibraryDTO {
	out := LibraryDTO{Path: library.Path(a.prefsPath), Entries: []LibraryEntryDTO{}, Keys: library.Keys()}
	sort.Strings(out.Keys)
	status := a.ctrl.LibraryStatus()
	out.Running = status.Running
	base := libraryBase(a.ctrl.Settings())
	out.OutputDir = base.OutputDir
	if out.Path == "" {
		return out
	}
	f, err := library.Read(out.Path)
	if errors.Is(err, os.ErrNotExist) {
		return out
	}
	out.Exists = true
	if err != nil {
		out.Error = err.Error()
		return out
	}
	if v, ok := f.Defaults["output-dir"]; ok {
		out.OutputDir = v.Text
	}
	titles := map[string]string{}
	for _, h := range a.History() {
		if _, ok := titles[h.URL]; !ok {
			titles[h.URL] = h.Title
		}
	}
	results := a.ctrl.LibraryResults()
	queued := map[string]bool{}
	for _, u := range status.Queued {
		queued[u] = true
	}
	for _, e := range f.Series {
		d := LibraryEntryDTO{URL: e.URL, Line: e.Line, Title: titles[e.URL], Options: map[string]string{}}
		for k, v := range e.Options {
			d.Options[k] = v.Text
		}
		switch {
		case status.Current == e.URL:
			d.State = "updating"
		case queued[e.URL]:
			d.State = "queued"
		}
		if r, ok := results[e.URL]; ok {
			d.Result = &LibraryResultDTO{Saved: r.Saved, Existing: r.Existing, Failed: r.Failed, Locked: r.Locked, Cancelled: r.Cancelled}
			if r.Err != nil {
				d.Result.Error, d.Result.ErrorMsg = r.Err.Text, r.Err
			} else if r.Title != e.URL {
				d.Title = r.Title
			}
		}
		s, _, err := f.Resolve(base, nil, e)
		switch {
		case err != nil:
			d.Problem = err.Error()
		case s.SeriesFolder && d.Title != "":
			d.Folder = core.SeriesFolderFor(s.OutputDir, d.Title, s.FolderLanguage)
		default:
			d.Folder = s.OutputDir
		}
		out.Entries = append(out.Entries, d)
	}

	return out
}

// LibraryAdd adds the loaded series to series.yaml, with the language and
// scanlation group it was loaded with
func (a *App) LibraryAdd() error {
	path, err := a.libraryPath()
	if err != nil {
		return err
	}
	if !a.ctrl.Loaded() {
		return uiErr("errors.loadFirst", nil, nil)
	}
	opts := map[string]string{}
	language, scanlator := a.ctrl.LoadedFilters()
	if language != "" {
		opts["language"] = language
	}
	if scanlator != "" {
		opts["scanlator"] = scanlator
	}
	err = library.AddEntry(path, a.ctrl.URL(), opts)
	a.ctrl.libraryChanged()

	return err
}

// LibrarySet makes opts the options of the entry of url (see library.SetEntry)
func (a *App) LibrarySet(url string, opts map[string]string) error {
	path, err := a.libraryPath()
	if err != nil {
		return err
	}
	err = library.SetEntry(path, url, opts)
	a.ctrl.libraryChanged()

	return err
}

// LibraryRemove takes the entry of url out of series.yaml; its files stay
func (a *App) LibraryRemove(url string) error {
	path, err := a.libraryPath()
	if err != nil {
		return err
	}
	err = library.RemoveEntry(path, url)
	a.ctrl.libraryChanged()

	return err
}

// LibraryUpdate downloads what's missing of the series of urls, every
// series of series.yaml when urls is empty, one after another
func (a *App) LibraryUpdate(urls []string) error {
	path, err := a.libraryPath()
	if err != nil {
		return err
	}
	f, err := library.Read(path)
	if err != nil {
		return err
	}
	if len(urls) == 0 {
		for _, e := range f.Series {
			urls = append(urls, e.URL)
		}
	}
	if len(urls) == 0 {
		return uiErr("errors.libraryEmpty", nil, nil)
	}
	a.ctrl.UpdateLibrary(path, libraryBase(a.ctrl.Settings()), urls)

	return nil
}

// LibraryStop stops the library's updates: the series updating stops
// starting chapters, and none of the ones waiting starts
func (a *App) LibraryStop() {
	a.ctrl.StopLibrary()
}

// LibraryShowFile opens the folder of series.yaml in the file manager
func (a *App) LibraryShowFile() error {
	path, err := a.libraryPath()
	if err != nil {
		return err
	}
	dir, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return err
	}

	return openInFileManager(dir)
}
