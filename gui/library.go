// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

import (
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
	running bool
	// queue is the series waiting, by url, and current the one updating
	queue   []libraryJob
	current string
	// group is the current series' download, nil while it's being opened
	group *group
	// stop is set by StopLibrary: the current series stops, and none starts
	stop bool
	// results are the last update of each series this session, by url
	results map[string]LibraryResult
	// gen counts the changes, for the window to read the tab again
	gen uint64
}

// libraryJob is one series to update: the url of its entry in the library
// at path, read again when its turn comes, and the settings under the file's
// (see libraryBase)
type libraryJob struct {
	path, url string
	base      grabber.Settings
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
// updating, the ones waiting, and the change count
type LibraryStatus struct {
	Running bool
	Current string
	Queued  []string
	Gen     uint64
}

// libraryBase is the settings a library entry starts from in the app (see
// library.File.Settings): the window's options, without what picks the
// loaded series' chapters and how they're packed (language, scanlator,
// volumes, bundle, skip-pages, folder language), which series.yaml gives
// each series, and saving into LibraryFolder inside the output folder.
func libraryBase(s grabber.Settings) grabber.Settings {
	s.Language, s.Scanlator, s.Volumes, s.SkipPages, s.FolderLanguage, s.Range = "", "", "", "", "", ""
	s.Bundle = false
	s.OutputDir = filepath.Join(s.OutputDir, LibraryFolder)

	return s
}

// UpdateLibrary queues the series of urls, in the library at path, for an
// update, after the ones queued already; a series queued or updating is
// left as it is. The series update one after another, each as a group of
// its own (see updateLibraryEntry), while the window's other downloads go on.
func (c *Controller) UpdateLibrary(path string, base grabber.Settings, urls []string) {
	c.mu.Lock()
	if c.lib.results == nil {
		c.lib.results = map[string]LibraryResult{}
	}
	added := 0
	for _, url := range urls {
		if c.libraryHasLocked(url) {
			continue
		}
		c.lib.queue = append(c.lib.queue, libraryJob{path: path, url: url, base: base})
		added++
	}
	start := added > 0 && !c.lib.running
	if start {
		c.lib.running, c.lib.stop = true, false
	}
	if added > 0 {
		c.lib.gen++
		c.appendMsgLocked(LogInfo, msg("log.libraryQueued", map[string]any{"count": added}))
	}
	c.mu.Unlock()
	c.emit()
	if start {
		go c.libraryLoop()
	}
}

// libraryHasLocked reports whether url is queued or updating. The caller
// holds c.mu.
func (c *Controller) libraryHasLocked(url string) bool {
	if c.lib.current == url {
		return true
	}
	for _, j := range c.lib.queue {
		if j.url == url {
			return true
		}
	}

	return false
}

// StopLibrary empties the queue and stops the series updating
func (c *Controller) StopLibrary() {
	c.mu.Lock()
	if !c.lib.running {
		c.mu.Unlock()
		return
	}
	c.lib.stop = true
	c.lib.queue = nil
	c.lib.gen++
	g := c.lib.group
	c.mu.Unlock()
	if g != nil {
		c.cancelGroups(func(x *group) bool { return x == g })
	}
	c.emit()
}

// LibraryStatus is the updates as they are now
func (c *Controller) LibraryStatus() LibraryStatus {
	c.mu.Lock()
	defer c.mu.Unlock()
	st := LibraryStatus{Running: c.lib.running, Current: c.lib.current, Gen: c.lib.gen, Queued: []string{}}
	for _, j := range c.lib.queue {
		st.Queued = append(st.Queued, j.url)
	}

	return st
}

// LibraryResults are the last update of each series this session, by url
func (c *Controller) LibraryResults() map[string]LibraryResult {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make(map[string]LibraryResult, len(c.lib.results))
	for k, v := range c.lib.results {
		out[k] = v
	}

	return out
}

// libraryLoop updates the queued series in turn until none is left
func (c *Controller) libraryLoop() {
	for {
		c.mu.Lock()
		if c.lib.stop || len(c.lib.queue) == 0 {
			c.lib.running, c.lib.stop, c.lib.queue, c.lib.current = false, false, nil, ""
			c.lib.gen++
			c.mu.Unlock()
			c.emit()
			return
		}
		job := c.lib.queue[0]
		c.lib.queue = c.lib.queue[1:]
		c.lib.current = job.url
		c.lib.gen++
		c.mu.Unlock()
		c.emit()

		r := c.updateLibraryEntry(job)

		c.mu.Lock()
		c.lib.results[job.url] = r
		c.lib.current, c.lib.group = "", nil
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
	if r.Err = messageOf(err); r.Err == nil {
		r.Err = &Message{Text: err.Error()}
	}

	return r
}

// updateLibraryEntry updates one series as the library command does (see
// core.Series.PrepareLibrary): the file is read again, the entry's settings
// worked out, the series opened, its folder language guessed and written
// once when the entry has none, and every chapter missing downloaded as a
// group of its own in the Activity pane
func (c *Controller) updateLibraryEntry(job libraryJob) LibraryResult {
	r := LibraryResult{Title: job.url}
	f, err := library.Read(job.path)
	if err != nil {
		return libraryFail(r, err)
	}
	var entry *library.Entry
	for i := range f.Series {
		if f.Series[i].URL == job.url {
			entry = &f.Series[i]
			break
		}
	}
	if entry == nil {
		return libraryFail(r, uiErr("errors.libraryGone", map[string]any{"url": job.url}, nil))
	}
	s, skip, err := f.Resolve(job.base, nil, *entry)
	if err != nil {
		return libraryFail(r, err)
	}

	// the browser stays open from the series' load to the end of its download
	release := c.hold()
	defer release()
	browser.SetVisible(s.BrowserVisible)
	settings := &s
	site, err := c.identifySite(job.url, settings)
	if err != nil {
		return libraryFail(r, err)
	}
	opened, err := core.Open(site, settings)
	if err != nil {
		return libraryFail(r, err)
	}
	r.Title = opened.Title
	write := func(lang string) error {
		written, err := library.WriteFolderLanguage(job.path, job.url, lang)
		switch {
		case err != nil:
			c.addMsg(LogWarn, msg("log.libraryLanguageNotWritten", map[string]any{"title": opened.Title, "language": lang, "path": job.path, "reason": err.Error()}))
		case written:
			c.addMsg(LogInfo, msg("log.libraryLanguageWritten", map[string]any{"title": opened.Title, "language": lang, "path": job.path}))
		}
		return err
	}
	_, chapters, u := opened.PrepareLibrary(write)
	r.Dir, r.Locked = u.Dir, u.Locked
	if len(chapters) == 0 {
		return r
	}

	// the group reads its own settings, with the folder language the update used
	gs := *settings
	gs.FolderLanguage = u.FolderLanguage
	series := opened.WithSettings(&gs)
	if gs.SeriesFolder {
		series = series.WithOutputDir(u.Dir)
	}
	numbers := make([]float64, len(chapters))
	all := make([]bool, len(chapters))
	for i, chap := range chapters {
		numbers[i], all[i] = chap.GetNumber(), true
	}
	volumes := gs.Volumes != ""
	rows := len(chapters)
	if gs.Bundle {
		rows = 1
	}
	if volumes {
		spec, _ := core.ParseVolumes(gs.Volumes)
		groups, loose, err := core.GroupVolumes(chapters, spec)
		if err != nil {
			return libraryFail(r, err)
		}
		rows = len(groups) + len(loose)
	}
	adult := false
	if a, ok := opened.Site.(grabber.AgeRated); ok {
		adult = a.AgeLimit() >= grabber.AgeAdult
	}

	c.mu.Lock()
	if c.lib.stop {
		c.mu.Unlock()
		r.Cancelled = true
		return r
	}
	// one series downloads once at a time (see Start)
	for _, g := range c.groups {
		if g.running && g.url == job.url {
			c.mu.Unlock()
			return libraryFail(r, uiErr("errors.libraryBusy", map[string]any{"title": opened.Title}, nil))
		}
	}
	g, ctx := c.newRunGroupLocked(groupStart{
		url:                job.url,
		series:             series,
		settings:           &gs,
		chapters:           chapters,
		skip:               skip,
		rng:                bundleRange(numbers, all),
		runinfo:            RunInfo{Chapters: len(chapters), Bundle: gs.Bundle, Volumes: volumes, Parts: gs.Volumes == core.VolumesParts, Rows: rows},
		hasDuplicates:      core.HasDuplicateChapterNumbers(opened.Chapters),
		hasGroupDuplicates: core.HasGroupDuplicates(opened.Chapters),
		adult:              adult,
	})
	c.lib.group = g
	rng := g.rng
	c.mu.Unlock()
	c.emit()

	c.run(ctx, g, series, chapters, skip, rng)

	c.mu.Lock()
	defer c.mu.Unlock()
	if s := g.summary; s != nil {
		r.Saved, r.Existing, r.Failed, r.Cancelled = s.Saved, s.Existing, len(s.Failures), s.Cancelled
		if s.Bundle != "" {
			r.Saved++
		}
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
