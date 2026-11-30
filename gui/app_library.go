// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

import (
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"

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
	// Error is why the file doesn't read, "" when it does, and ErrorMsg the
	// same in the window's language when it's a common mistake
	Error    string   `json:"error"`
	ErrorMsg *Message `json:"errorMsg,omitempty"`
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
	// At and Key name the entry for a change (library.Ref): its position as
	// read, and its url and language
	At  int    `json:"at"`
	Key string `json:"key"`
	URL string `json:"url"`
	// Title is the series' title from its last update this session, ""
	// before it has one
	Title string `json:"title"`
	Line  int    `json:"line"`
	// Options are the entry's own keys, as written
	Options map[string]string `json:"options"`
	// Folder is where it saves: the folder of its last update this session,
	// else the folder that holds the series folders
	Folder string `json:"folder"`
	// Problem is why its settings don't work, "" when they do, and
	// ProblemMsg the same in the window's language when it's a common mistake
	Problem    string   `json:"problem"`
	ProblemMsg *Message `json:"problemMsg,omitempty"`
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

// LibraryRefDTO names an entry for an update: its At and Key (see LibraryEntryDTO)
type LibraryRefDTO struct {
	At  int    `json:"at"`
	Key string `json:"key"`
}

func (r LibraryRefDTO) ref() library.Ref { return library.Ref{At: r.At, Key: r.Key} }

// libraryMessage is err in the window's language when it's one of the
// library's common mistakes (library.Problem, a setting the download checks
// refuse), nil otherwise
func libraryMessage(err error) *Message {
	if m := messageOf(err); m != nil {
		return m
	}
	var p *library.Problem
	if errors.As(err, &p) {
		args := map[string]any{"line": p.Line, "key": p.Key, "value": p.Value, "other": p.Other}
		var m Message
		switch p.Code {
		case "unknownKey":
			m = msg("errors.library.unknownKey", args)
		case "notSingle":
			m = msg("errors.library.notSingle", args)
		case "twice":
			m = msg("errors.library.twice", args)
		case "notBool":
			m = msg("errors.library.notBool", args)
		case "notNumber":
			m = msg("errors.library.notNumber", args)
		case "notSmall":
			m = msg("errors.library.notSmall", args)
		case "badValue":
			m = msg("errors.library.badValue", args)
		case "noURL":
			m = msg("errors.library.noURL", args)
		case "notEntry":
			m = msg("errors.library.notEntry", args)
		case "sameSeries":
			m = msg("errors.library.sameSeries", args)
		case "skipExisting":
			m = msg("errors.library.skipExisting", args)
		case "secondDoc":
			m = msg("errors.library.secondDoc", args)
		case "escape":
			m = msg("errors.library.escape", args)
		case "notMapping":
			m = msg("errors.library.notMapping", args)
		case "notList":
			m = msg("errors.library.notList", args)
		case "unknownTop":
			m = msg("errors.library.unknownTop", args)
		case "expectedKeys":
			m = msg("errors.library.expectedKeys", args)
		default:
			return nil
		}
		return &m
	}
	var serr *core.SettingError
	if errors.As(err, &serr) {
		m := msg("errors.library.setting", map[string]any{"key": serr.Setting, "value": serr.Value, "reason": serr.Err.Error()})
		return &m
	}

	return nil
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
		out.Error, out.ErrorMsg = err.Error(), libraryMessage(err)
		return out
	}
	if v, ok := f.Defaults["output-dir"]; ok {
		out.OutputDir = v.Text
	}
	results := a.ctrl.LibraryResults()
	queued := map[string]bool{}
	for _, u := range status.Queued {
		queued[u] = true
	}
	for i, e := range f.Series {
		d := LibraryEntryDTO{At: i, Key: e.Key(), URL: e.URL, Line: e.Line, Options: map[string]string{}}
		for k, v := range e.Options {
			d.Options[k] = v.Text
		}
		// a typo shows in the form too, for its field to be emptied
		for k, v := range e.Bad {
			d.Options[k] = v.Text
		}
		switch {
		case e.URL != "" && status.Current == d.Key:
			d.State = "updating"
		case e.URL != "" && queued[d.Key]:
			d.State = "queued"
		}
		dir := ""
		if r, ok := results[d.Key]; ok && e.URL != "" {
			d.Result = &LibraryResultDTO{Saved: r.Saved, Existing: r.Existing, Failed: r.Failed, Locked: r.Locked, Cancelled: r.Cancelled}
			if r.Err != nil {
				d.Result.Error, d.Result.ErrorMsg = r.Err.Text, r.Err
			} else if r.Title != e.URL {
				d.Title, dir = r.Title, r.Dir
			}
		}
		s, _, err := f.Resolve(base, nil, e)
		switch {
		case err != nil:
			d.Problem, d.ProblemMsg = err.Error(), libraryMessage(err)
		case dir != "":
			d.Folder = dir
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

	return libraryEditErr(err, a.ctrl.URL())
}

// LibraryAddURL adds url to series.yaml with no options of its own, the
// URL field at the end of the tab's list: the series doesn't have to be
// loaded first
func (a *App) LibraryAddURL(url string) error {
	path, err := a.libraryPath()
	if err != nil {
		return err
	}
	url = strings.TrimSpace(url)
	if !strings.HasPrefix(url, "https://") && !strings.HasPrefix(url, "http://") {
		return uiErr("errors.libraryNotURL", nil, nil)
	}
	err = library.AddEntry(path, url, nil)
	a.ctrl.libraryChanged()

	return libraryEditErr(err, url)
}

// libraryEditErr is err of a change to the file, in the window's language
// when it's a common one
func libraryEditErr(err error, url string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, library.ErrEntryGone) {
		return uiErr("errors.libraryGone", map[string]any{"url": url}, err)
	}
	if m := libraryMessage(err); m != nil {
		return &uiError{Message: *m, err: err}
	}

	return err
}

// LibrarySet changes the keys of changes in the entry at, key, and only
// those, so a value written since the form opened stays; "" takes a key out
// (see library.SetEntry)
func (a *App) LibrarySet(at int, key string, changes map[string]string) error {
	path, err := a.libraryPath()
	if err != nil {
		return err
	}
	err = library.SetEntry(path, library.Ref{At: at, Key: key}, changes)
	a.ctrl.libraryChanged()

	return libraryEditErr(err, urlOfKey(key))
}

// LibraryRemove takes the entry at, key out of series.yaml; its files stay
func (a *App) LibraryRemove(at int, key string) error {
	path, err := a.libraryPath()
	if err != nil {
		return err
	}
	err = library.RemoveEntry(path, library.Ref{At: at, Key: key})
	a.ctrl.libraryChanged()

	return libraryEditErr(err, urlOfKey(key))
}

// urlOfKey is the url of an entry's key, for messages
func urlOfKey(key string) string {
	url, _, _ := strings.Cut(key, "\x00")
	return url
}

// LibraryUpdate downloads what's missing of the series of refs, every
// series of series.yaml when refs is empty, one after another. An entry with
// a problem is queued too, and fails alone with it.
func (a *App) LibraryUpdate(refs []LibraryRefDTO) error {
	path, err := a.libraryPath()
	if err != nil {
		return err
	}
	f, err := library.Read(path)
	if err != nil {
		return libraryEditErr(err, "")
	}
	var want []library.Ref
	for _, r := range refs {
		want = append(want, r.ref())
	}
	if len(refs) == 0 {
		for i, e := range f.Series {
			if e.URL != "" {
				want = append(want, f.RefOf(i))
			}
		}
	}
	jobs := libraryJobs(path, a.ctrl.Settings(), f, want)
	if len(jobs) == 0 {
		return uiErr("errors.libraryEmpty", nil, nil)
	}

	return a.ctrl.UpdateLibrary(jobs)
}

// LibraryStop stops the library's updates, as Cancel does: the series
// updating stops starting chapters, and none of the ones waiting starts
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
