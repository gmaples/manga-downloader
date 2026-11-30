// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

import (
	"context"
	"path/filepath"

	"github.com/elboletaire/manga-downloader/browser"
	"github.com/elboletaire/manga-downloader/core"
	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/library"
)

// LibraryFolder is the folder inside the app's output folder that a library
// saves into when series.yaml's defaults name no output-dir
const LibraryFolder = "Manga Downloader"

// libraryState is the Library tab's updates: the series waiting, the one
// updating and how each one's last update went. It's guarded by the
// controller's mu.
type libraryState struct {
	// running is set from Update all to the end of the list. The window's
	// run is held (Controller.running) for all that time, so a load or a
	// download of its own waits until the list ends, as during any run.
	running bool
	// queue is the series waiting, and current the key of the one updating
	// (library.Entry.Key)
	queue   []libraryJob
	current string
	// stop is set by Cancel or StopLibrary: the series updating stops
	// starting chapters, and none of the ones waiting starts
	stop bool
	// results are the last update of each series this session, by key
	results map[string]LibraryResult
	// gen counts the changes, for the window to read the tab again
	gen uint64
}

// libraryJob is one series to update: its entry in the library at path, read
// again when its turn comes, and the settings under the file's (see
// libraryBase)
type libraryJob struct {
	path string
	ref  library.Ref
	url  string
	base grabber.Settings
}

// LibraryResult is how a series' last update went
type LibraryResult struct {
	Title string
	// Dir is the folder it saved into
	Dir string
	// Saved, Existing and Failed count the files saved, the ones already
	// there and the failures; Locked the chapters left out because they
	// can't be read logged out
	Saved, Existing, Failed, Locked int
	// Err is why the series couldn't be updated at all, nil when it could
	Err *Message
	// Cancelled is set when it was stopped before it ended
	Cancelled bool
}

// LibraryStatus is the updates as they are: whether they run, the series
// updating, the ones waiting (by key), and the change count
type LibraryStatus struct {
	Running bool
	Current string
	Queued  []string
	Gen     uint64
}

// libraryBase is the settings a library entry starts from in the app (see
// library.File.Settings): the window's options, without what picks the
// loaded series' chapters and how they're packed (language, scanlator,
// volumes, bundle, skip-pages), which series.yaml gives each series, and
// saving into LibraryFolder inside the output folder.
func libraryBase(s grabber.Settings) grabber.Settings {
	s.Language, s.Scanlator, s.Volumes, s.SkipPages, s.Range = "", "", "", "", ""
	s.Bundle = false
	s.OutputDir = filepath.Join(s.OutputDir, LibraryFolder)

	return s
}

// libraryJobs are the jobs of the entries of the library at path that refs
// name, with the settings of the window's options s; an entry gone from the
// file since it was read is left out
func libraryJobs(path string, s grabber.Settings, f *library.File, refs []library.Ref) []libraryJob {
	base := libraryBase(s)
	var out []libraryJob
	for _, r := range refs {
		at := f.Locate(r)
		if at < 0 {
			continue
		}
		out = append(out, libraryJob{path: path, ref: f.RefOf(at), url: f.Series[at].URL, base: base})
	}

	return out
}

// UpdateLibrary updates the series of jobs one after another, each with its
// entry's settings, its rows in the Activity tab as that series' run. While
// the list runs, it adds jobs after the ones queued; a series queued or
// updating is left as it is. A load or a download of the window's own
// refuses it (errBusy), as it refuses a second download.
func (c *Controller) UpdateLibrary(jobs []libraryJob) error {
	c.mu.Lock()
	if !c.lib.running && (c.loading || c.running) {
		c.mu.Unlock()
		return errBusy
	}
	if c.lib.results == nil {
		c.lib.results = map[string]LibraryResult{}
	}
	added := 0
	for _, j := range jobs {
		if c.libraryQueuedLocked(j.ref.Key) || c.lib.current == j.ref.Key {
			continue
		}
		c.lib.queue = append(c.lib.queue, j)
		added++
	}
	if added == 0 {
		c.mu.Unlock()
		return nil
	}
	c.lib.gen++
	c.appendMsgLocked(LogInfo, msg("log.libraryQueued", map[string]any{"count": added}))
	var ctx context.Context
	start := !c.lib.running
	if start {
		var cancel context.CancelFunc
		ctx, cancel = context.WithCancel(context.Background())
		c.cancel = cancel
		c.running, c.cancelling = true, false
		c.lib.running, c.lib.stop = true, false
	}
	c.mu.Unlock()
	c.emit()
	if start {
		go c.libraryLoop(ctx)
	}

	return nil
}

// libraryQueuedLocked reports whether the entry of key is waiting to
// update. The caller holds c.mu.
func (c *Controller) libraryQueuedLocked(key string) bool {
	for _, j := range c.lib.queue {
		if j.ref.Key == key {
			return true
		}
	}

	return false
}

// StopLibrary stops the updates, as Cancel does while they run: the series
// updating stops starting chapters, and none of the ones waiting starts
func (c *Controller) StopLibrary() {
	c.mu.Lock()
	running := c.lib.running
	c.mu.Unlock()
	if running {
		c.Cancel()
	}
}

// stopLibraryLocked empties the queue and ends the list after the series
// updating. The caller holds c.mu.
func (c *Controller) stopLibraryLocked() {
	if !c.lib.running {
		return
	}
	c.lib.stop = true
	c.lib.queue = nil
	c.lib.gen++
}

// LibraryStatus is the updates as they are now
func (c *Controller) LibraryStatus() LibraryStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := LibraryStatus{Running: c.lib.running, Current: c.lib.current, Gen: c.lib.gen, Queued: []string{}}
	for _, j := range c.lib.queue {
		st.Queued = append(st.Queued, j.ref.Key)
	}

	return st
}

// LibraryResults are the last update of each series this session, by key
func (c *Controller) LibraryResults() map[string]LibraryResult {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]LibraryResult, len(c.lib.results))
	for k, v := range c.lib.results {
		out[k] = v
	}

	return out
}

// libraryLoop updates the queued series in turn until none is left, then
// lets the window's run go
func (c *Controller) libraryLoop(ctx context.Context) {
	for {
		c.mu.Lock()
		if c.lib.stop || len(c.lib.queue) == 0 {
			c.lib.running, c.lib.stop, c.lib.queue, c.lib.current = false, false, nil, ""
			c.lib.gen++
			c.running = false
			if c.cancel != nil {
				c.cancel()
				c.cancel = nil
			}
			c.mu.Unlock()
			c.emit()
			return
		}
		job := c.lib.queue[0]
		c.lib.queue = c.lib.queue[1:]
		c.lib.current = job.ref.Key
		c.lib.gen++
		c.mu.Unlock()
		c.emit()

		r := c.updateLibraryEntry(ctx, job)

		c.mu.Lock()
		c.lib.results[job.ref.Key] = r
		c.lib.current = ""
		c.lib.gen++
		if r.Err != nil {
			c.appendMsgLocked(LogError, msg("log.libraryFailed", map[string]any{"url": job.url, "reason": r.Err.Text}))
		} else if !r.Cancelled {
			c.appendMsgLocked(LogInfo, msg("log.libraryUpdated", map[string]any{"title": r.Title, "saved": r.Saved, "existing": r.Existing, "failed": r.Failed}))
		}
		c.mu.Unlock()
		c.emit()
	}
}

// libraryFail is a result for a series that couldn't be updated
func libraryFail(r LibraryResult, err error) LibraryResult {
	if r.Err = libraryMessage(err); r.Err == nil {
		r.Err = &Message{Text: err.Error()}
	}

	return r
}

// updateLibraryEntry updates one series as the library command does (see
// core.Series.PrepareLibrary): the file is read again, the entry's settings
// worked out, the series opened apart from the one loaded in the window, and
// every chapter missing downloaded as the Activity tab's run
func (c *Controller) updateLibraryEntry(ctx context.Context, job libraryJob) LibraryResult {
	r := LibraryResult{Title: job.url}
	f, err := library.Read(job.path)
	if err != nil {
		return libraryFail(r, err)
	}
	at := f.Locate(job.ref)
	if at < 0 {
		return libraryFail(r, uiErr("errors.libraryGone", map[string]any{"url": job.url}, nil))
	}
	s, skip, err := f.Resolve(job.base, nil, f.Series[at])
	if err != nil {
		return libraryFail(r, err)
	}

	// the browser stays open from the series' load to the end of its download
	browser.SetVisible(s.BrowserVisible)
	release := browser.Hold()
	defer release()
	settings := &s
	site, err := c.identifySite(job.url, settings)
	if err != nil {
		return libraryFail(r, err)
	}
	series, err := core.Open(site, settings)
	if err != nil {
		return libraryFail(r, err)
	}
	r.Title = series.Title
	chapters, u := series.PrepareLibrary()
	r.Dir, r.Locked = u.Dir, u.Locked
	if len(chapters) == 0 {
		return r
	}

	numbers := make([]float64, len(chapters))
	all := make([]bool, len(chapters))
	for i, chap := range chapters {
		numbers[i], all[i] = chap.GetNumber(), true
	}
	volumes := s.Volumes != ""
	parts := s.Volumes == core.VolumesParts
	rows := len(chapters)
	if s.Bundle {
		rows = 1
	}
	if volumes {
		spec, _ := core.ParseVolumes(s.Volumes)
		groups, loose, err := core.GroupVolumes(chapters, spec)
		if err != nil {
			return libraryFail(r, err)
		}
		rows = len(groups) + len(loose)
	}

	c.mu.Lock()
	if c.lib.stop || ctx.Err() != nil {
		c.mu.Unlock()
		r.Cancelled = true
		return r
	}
	rng := bundleRange(numbers, all)
	c.resetRunLocked(s.Bundle, rng, RunInfo{Chapters: len(chapters), Bundle: s.Bundle, Volumes: volumes, Parts: parts, Rows: rows})
	c.appendMsgLocked(LogInfo, msg("log.downloading", map[string]any{"count": len(chapters), "title": series.Title}))
	c.mu.Unlock()
	c.emit()

	file, err := series.Download(ctx, chapters, skip, rng, events{c})

	c.mu.Lock()
	sum := c.summarizeLocked(series, file, err)
	c.mu.Unlock()
	c.emit()
	r.Saved, r.Existing, r.Failed, r.Cancelled = sum.Saved, sum.Existing, len(sum.Failures), sum.Cancelled
	if sum.Bundle != "" {
		r.Saved++
	}

	return r
}

// libraryChanged tells the window the library's file changed, so the tab
// reads it again
func (c *Controller) libraryChanged() {
	c.mu.Lock()
	c.lib.gen++
	c.mu.Unlock()
	c.emit()
}
