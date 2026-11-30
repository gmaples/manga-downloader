// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

// Fork-only: the controller's download groups (Start, run, Cancel, Shutdown
// and the core.Events renderer each group owns), moved out of controller.go
// so that file keeps upstream's shape.

import (
	"context"
	"errors"
	"os"
	"strings"
	"time"

	"github.com/elboletaire/manga-downloader/browser"
	"github.com/elboletaire/manga-downloader/core"
	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/ranges"
	"github.com/elboletaire/manga-downloader/ratelimit"
)

// Cancelling reports whether every running group has been asked to stop
// (false when none runs)
func (c *Controller) Cancelling() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	some := false
	for _, g := range c.groups {
		if g.running {
			if !g.cancelling {
				return false
			}
			some = true
		}
	}
	return some
}

// Running reports whether any group is downloading
func (c *Controller) Running() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.runningLocked()
}

// Start validates the settings and starts downloading the selected chapters
// in the background. Validation errors are returned synchronously.
//
// Each Start is a group of its own, which runs alongside the groups already
// running. The group keeps the settings as they are now: the window carries on
// with a copy, so a later Configure never reaches it.
func (c *Controller) Start() error {
	c.mu.Lock()
	if c.loading {
		c.mu.Unlock()
		return errBusy
	}
	if c.series == nil {
		c.mu.Unlock()
		return uiErr("errors.loadFirst", nil, nil)
	}
	if c.filtersChanged() {
		c.mu.Unlock()
		return uiErr("errors.filtersChanged", nil, nil)
	}
	// one series downloads once at a time: while it does, of this load or of
	// a reload of its URL, Download adds to its run instead
	if g := c.seriesGroupLocked(); g != nil {
		// the group's run holds the browser, so the load's hold can go
		loadRelease := c.loadRelease
		c.loadRelease = nil
		err := c.queueLocked(g)
		if loadRelease != nil {
			loadRelease()
		}
		return err
	}
	// volume mode packs the Volumes box, which isn't saved with the options;
	// a parts run has no box
	volumes := c.settings.Volumes != ""
	parts := c.settings.Volumes == core.VolumesParts
	if volumes && !parts {
		c.settings.Volumes = c.runVolumes()
	}
	skip, err := core.Validate(c.settings)
	if err != nil {
		c.mu.Unlock()
		return err
	}

	var chapters grabber.Filterables
	var numbers []float64
	var selected []bool
	for i, chap := range c.series.Chapters {
		numbers = append(numbers, chap.GetNumber())
		selected = append(selected, c.selected[i])
		if c.selected[i] {
			chapters = append(chapters, chap)
		}
	}
	if len(chapters) == 0 {
		c.mu.Unlock()
		return uiErr("errors.selectOne", nil, nil)
	}
	// the run's folder: the picked one, or with series folders on, the
	// series' folder inside it, made now, as the archivers make no folders
	outDir := runDir(c.settings, c.series)
	if outDir != c.settings.OutputDir {
		// made with the controller free, as a card can be slow to answer;
		// a load or another Start of the series meanwhile wins
		series := c.series
		c.mu.Unlock()
		err := mkdirAll(outDir, 0o755)
		c.mu.Lock()
		if err != nil {
			c.mu.Unlock()
			return uiErr("errors.seriesFolder", map[string]any{"path": outDir}, err)
		}
		if c.loading || c.series != series || c.seriesGroupLocked() != nil {
			c.mu.Unlock()
			return errBusy
		}
	}
	rows := len(chapters)
	if c.settings.Bundle {
		rows = 1
	}
	if volumes {
		// grouped here too, so a site without volumes is refused before the
		// run starts rather than failing it
		spec, _ := core.ParseVolumes(c.settings.Volumes)
		groups, loose, err := core.GroupVolumes(chapters, spec)
		if err != nil {
			c.mu.Unlock()
			return err
		}
		rows = len(groups) + len(loose)
	}

	// the group takes the settings as they are, and the window goes on with a
	// copy. The site, which no other running group uses (see above), reads them.
	settings := c.settings
	c.settings = new(grabber.Settings)
	*c.settings = *settings
	series := c.series.WithSettings(settings)
	if outDir != settings.OutputDir {
		// a copy that saves there, so the picked folder stays the option
		series = series.WithOutputDir(outDir)
	}
	g, ctx := c.newRunGroupLocked(groupStart{
		url:                c.url,
		series:             series,
		settings:           settings,
		chapters:           chapters,
		skip:               skip,
		rng:                bundleRange(numbers, selected),
		runinfo:            RunInfo{Chapters: len(chapters), Bundle: settings.Bundle, Volumes: volumes, Parts: parts, Rows: rows},
		hasDuplicates:      c.hasDuplicates,
		hasGroupDuplicates: c.hasGroupDuplicates,
		adult:              c.adult,
	})
	c.rememberStartLocked()
	rng := g.rng
	loadRelease := c.loadRelease
	c.loadRelease = nil
	c.mu.Unlock()
	c.emit()

	// the browser's visibility is read when it starts, so it must follow the
	// option as of this run, not the one in force when the series was loaded
	browser.SetVisible(settings.BrowserVisible)
	// Hold keeps the browser open; releasing closes it when the last group is done
	release := c.hold()
	// taken over from the load, after the run's own hold, so the browser the
	// load opened stays open for this run instead of closing and reopening
	if loadRelease != nil {
		loadRelease()
	}
	go func() {
		defer release()
		c.run(ctx, g, series, chapters, skip, rng)
	}()
	return nil
}

// groupStart is what a new group downloads: its series, with the group's
// settings and folder, the chapters of its first pass and how they're packed
type groupStart struct {
	url      string
	series   *core.Series
	settings *grabber.Settings
	chapters grabber.Filterables
	skip     []ranges.Range
	rng      string
	runinfo  RunInfo
	// hasDuplicates and hasGroupDuplicates are the listing's, for the
	// release labels, and adult is set when the site rates the series 18+
	hasDuplicates, hasGroupDuplicates, adult bool
	// lib is the library update the group is, nil for a download of the window
	lib *libraryJob
}

// newRunGroupLocked adds a running group for p and records it, for Start and
// the library's updates; the caller runs it (see run) with the context
// returned, which cancelling the group cancels. The caller holds c.mu.
func (c *Controller) newRunGroupLocked(p groupStart) (*group, context.Context) {
	ctx, cancel := context.WithCancel(context.Background())
	g := newGroup()
	c.lastID++
	g.id = c.lastID
	g.title = p.series.Title
	g.url = p.url
	g.site = p.series.Site
	g.cancel = cancel
	g.stop = ctx.Done()
	g.running = true
	g.hasDuplicates, g.hasGroupDuplicates = p.hasDuplicates, p.hasGroupDuplicates
	g.rng = p.rng
	g.runinfo = p.runinfo
	g.settings = p.settings
	setSiteSettings(g.site, p.settings)
	if p.settings.Bundle {
		g.bundle = &Job{}
		g.bundle.setTitle(msg("job.title.bundle", map[string]any{"range": g.rng}))
		g.bundle.setStatus(msg("job.phase.gathering", nil))
		g.jobs = append(g.jobs, g.bundle)
	}
	c.groups = append(c.groups, g)
	g.series, g.skip = p.series, p.skip
	g.siteKey = ratelimit.SiteKey(g.site.BaseUrl())
	if g.siteKey == "" {
		g.siteKey = ratelimit.SiteKey(g.url)
	}
	for _, chap := range p.chapters {
		g.keys[chapKey(chap)] = true
	}
	g.adult = p.adult
	g.lib = p.lib
	g.chapters = append(g.chapters, p.chapters...)
	c.dropRestoredLocked(g.url)
	c.recordGroupLocked(g)
	c.kickHistory()
	c.appendMsgLocked(LogInfo, msg("log.downloading", map[string]any{"count": len(p.chapters), "title": p.series.Title}))

	return g, ctx
}

// run is the download goroutine of group g. It downloads chapters, then each
// pass added to the group while it runs (see queueLocked), in turn, unless the
// group was cancelled, and sums them up in one summary.
func (c *Controller) run(ctx context.Context, g *group, series *core.Series, chapters grabber.Filterables, skip []ranges.Range, rng string) {
	s := &Summary{
		Dir:     series.OutputDir(),
		Bundled: g.bundle != nil,
		Parts:   g.runinfo.Parts,
	}
	// the outcome of each pass that isn't one of its chapters' (see endPassLocked)
	var extra []Failure
	var bundles []string
	existing := 0
	for {
		saved := g.savedNow(c)
		file, err := series.Download(ctx, chapters, skip, rng, events{c, g})

		c.mu.Lock()
		f, bundle, exists := c.endPassLocked(g, s, len(chapters), g.stats.saved-saved, file, err)
		if bundle != "" || exists > 0 {
			// a bundle saved, or already there, holds every chapter of the pass
			for _, chap := range chapters {
				g.done[chapKey(chap)] = true
			}
		}
		c.recordGroupLocked(g)
		c.kickHistory()
		extra = append(extra, f...)
		if bundle != "" {
			bundles = append(bundles, bundle)
		}
		existing += exists
		if ctx.Err() != nil || len(g.pending) == 0 {
			break
		}
		next := g.pending[0]
		g.pending = g.pending[1:]
		chapters, rng = next.chapters, next.rng
		if g.bundle != nil {
			g.bundle = &Job{}
			g.bundle.setTitle(msg("job.title.bundle", map[string]any{"range": rng}))
			g.bundle.setStatus(msg("job.phase.gathering", nil))
			g.jobs = append(g.jobs, g.bundle)
		}
		c.mu.Unlock()
		c.emit()
	}
	defer func() {
		c.mu.Unlock()
		c.emit()
	}()

	s.Saved = g.stats.saved
	s.Volumes = g.stats.volumes
	s.Skipped = g.stats.skipped
	s.Existing = g.stats.existing + existing
	s.Failures = append(g.stats.failures, extra...)
	s.Bundle = strings.Join(bundles, ", ")
	g.summary = s
	g.running = false
	g.pending = nil
	clear(g.flights)
	clear(g.flightOf)
	c.lastEnd++
	g.ended = c.lastEnd
	// the group's context is released with it
	if g.cancel != nil {
		g.cancel()
		g.cancel = nil
	}
}

// Cancel stops every running group from starting new chapters, and the
// library's updates from starting another series. Chapters already in flight
// finish. It's a no-op when nothing runs or every group was cancelled already.
func (c *Controller) Cancel() {
	c.StopLibrary()
	c.cancelGroups(func(*group) bool { return true })
}

// mkdirAll is os.MkdirAll; tests slow it down
var mkdirAll = os.MkdirAll

// shutdownWait bounds how long quitting waits for a run to wind down and for
// the browser to close, so a stuck render can't hang the window's exit
const shutdownWait = 3 * time.Second

// Shutdown cancels any run and closes the browser, so Chrome doesn't outlive
// the app. It waits at most shutdownWait for each step. Safe to call more
// than once.
func (c *Controller) Shutdown() {
	c.Cancel()
	deadline := time.Now().Add(shutdownWait)
	for c.Running() && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	// what the groups got to, for the next launch's Activity pane
	c.mu.Lock()
	for _, g := range c.groups {
		c.recordGroupLocked(g)
	}
	c.mu.Unlock()
	c.saveHistoryNow()
	done := make(chan struct{})
	go func() {
		browser.Close()
		close(done)
	}()
	select {
	case <-done:
	case <-time.After(shutdownWait):
	}
}

// events maps core.Events onto group g's state. Each method takes the
// controller's lock itself; core calls them from several goroutines at once.
type events struct {
	c *Controller
	g *group
}

var _ core.Events = events{}

// advance moves a row into the archiving phase at its first archived step,
// the point the CLI's bar switches its label: the downloads fill the bar up
// to the download share and no further. Callers hold mu.
func advance(j *Job) {
	if j.State == JobDownloading && j.Done > j.Total*core.DownloadWeight/(core.DownloadWeight+core.ArchiveWeight) {
		j.State = JobArchiving
	}
}

func (e events) BundleStart(pages int64) {
	c, g := e.c, e.g
	c.mu.Lock()
	if g.bundle != nil {
		g.bundle.Total = pages * (core.DownloadWeight + core.ArchiveWeight)
		// a corrected total comes again mid-download, so keep the status a chapter set
		if g.bundle.StatusMsg != nil && g.bundle.StatusMsg.Key == "job.phase.gathering" {
			g.bundle.setStatus(msg("job.phase.downloading", nil))
		}
	}
	c.mu.Unlock()
	c.emit()
}

func (e events) Fetching(listed grabber.Filterable) {
	c, g := e.c, e.g
	c.mu.Lock()
	g.trackFetching(c, listed)
	// a bundle or a volume has its own row
	if g.bundle == nil && g.listedVol[listed] == nil {
		j := &Job{Title: grabber.ChapterLabel(listed), Tags: g.releaseTags(listed), Number: listed.GetNumber(), State: JobFetching, Key: chapKey(listed)}
		j.setStatus(msg("job.status.fetching", nil))
		g.jobs = append(g.jobs, j)
		g.fetching[listed] = j
	}
	c.mu.Unlock()
	c.emit()
}

func (e events) Fetched(listed grabber.Filterable, ch *grabber.Chapter) {
	c, g := e.c, e.g
	c.mu.Lock()
	g.trackFetched(listed, ch)
	if j := g.fetching[listed]; j != nil {
		// the fetched chapter's title can differ from the listing's
		j.Title, j.Tags = grabber.ChapterLabel(ch), g.releaseTags(ch)
		g.byChap[ch] = j
		delete(g.fetching, listed)
	}
	c.mu.Unlock()
	c.emit()
}

func (e events) FetchFailed(listed grabber.Filterable, err error) {
	c, g := e.c, e.g
	c.mu.Lock()
	g.trackFetchFailed(c, listed, err)
	g.stats.failures = append(g.stats.failures, newFailure(g.releaseLabel(listed), err))
	if j := g.fetching[listed]; j != nil {
		j.State = JobFailed
		j.setReasonErr(err)
		j.clearStatus()
		delete(g.fetching, listed)
	} else if g.bundle == nil && g.listedVol[listed] == nil {
		j := &Job{Title: grabber.ChapterLabel(listed), Tags: g.releaseTags(listed), Number: listed.GetNumber(), State: JobFailed, Key: chapKey(listed)}
		j.setReasonErr(err)
		g.jobs = append(g.jobs, j)
	}
	c.appendMsgLocked(LogError, msg("log.errorFetching", map[string]any{"label": g.releaseLabel(listed), "reason": err.Error()}))
	c.mu.Unlock()
	c.emit()
}

func (e events) Skipped(ch *grabber.Chapter) {
	c, g := e.c, e.g
	c.mu.Lock()
	g.trackSkipped(c, ch)
	g.stats.skipped++
	if g.bundle == nil && g.chapVol[ch] == nil {
		g.endRow(ch, JobSkipped, msg("job.reason.skipped", nil))
	}
	c.appendMsgLocked(LogWarn, msg("log.skipping", map[string]any{"label": g.releaseLabel(ch)}))
	c.mu.Unlock()
	c.emit()
}

// Exists is a chapter left out because its file is already in the output folder.
// Its row is the one Fetching made, or the fetched chapter's (after the
// re-check), or a new one when the check ran before any fetch.
func (e events) Exists(listed grabber.Filterable, name string) {
	c, g := e.c, e.g
	c.mu.Lock()
	g.stats.existing++
	g.trackExists(c, listed)
	reason := msg("job.reason.exists", map[string]any{"name": name})
	j := g.fetching[listed]
	if ch, ok := listed.(*grabber.Chapter); j == nil && ok {
		j = g.byChap[ch]
	}
	if j != nil {
		j.State = JobSkipped
		j.setReason(reason)
		j.clearStatus()
		delete(g.fetching, listed)
	} else if g.bundle == nil {
		j = &Job{Title: grabber.ChapterLabel(listed), Tags: g.releaseTags(listed), Number: listed.GetNumber(), State: JobSkipped}
		j.setReason(reason)
		g.jobs = append(g.jobs, j)
	}
	c.appendMsgLocked(LogInfo, msg("log.exists", map[string]any{"name": name}))
	c.mu.Unlock()
	c.emit()
}

func (e events) FilenameFailed(ch *grabber.Chapter, err error) {
	c, g := e.c, e.g
	c.mu.Lock()
	g.trackFilenameFailed(ch)
	reason := msg("job.reason.filename", map[string]any{"reason": err.Error()})
	g.stats.failures = append(g.stats.failures, windowFailure(g.releaseLabel(ch), reason))
	if g.bundle == nil {
		g.endRow(ch, JobFailed, reason)
	}
	c.appendMsgLocked(LogError, msg("log.errorFilename", map[string]any{"label": g.releaseLabel(ch), "reason": err.Error()}))
	c.mu.Unlock()
	c.emit()
}

func (e events) Started(ch *grabber.Chapter) {
	c, g := e.c, e.g
	c.mu.Lock()
	g.trackStarted(c, ch)
	if g.bundle != nil {
		g.bundle.setStatus(msg("job.phase.downloadingLabel", map[string]any{"label": g.releaseLabel(ch)}))
	} else if j := g.chapVol[ch]; j != nil {
		// its row is too narrow for the chapter's title: the phase and
		// percentage say enough. The bar moves with VolumeProgress.
		j.clearStatus()
	} else if j := g.byChap[ch]; j != nil {
		// the row Fetching made becomes the downloading one
		j.Total = ch.PagesCount * (core.DownloadWeight + core.ArchiveWeight)
		j.State = JobDownloading
		j.clearStatus()
	} else {
		// the CLI's bar: each page's download and archive steps
		j := &Job{Title: grabber.ChapterLabel(ch), Tags: g.releaseTags(ch), Number: ch.GetNumber(), Total: ch.PagesCount * (core.DownloadWeight + core.ArchiveWeight), State: JobDownloading, Key: g.keyOf(ch)}
		g.jobs = append(g.jobs, j)
		g.byChap[ch] = j
	}
	c.mu.Unlock()
	c.emit()
}

func (e events) Page(ch *grabber.Chapter, idx int, err error) {
	c, g := e.c, e.g
	c.mu.Lock()
	g.trackPage(ch, err)
	if err != nil {
		c.appendMsgLocked(LogError, msg("log.errorPage", map[string]any{"page": idx + 1, "label": g.releaseLabel(ch), "reason": err.Error()}))
	} else if j := g.jobFor(ch); j != nil && !j.Volume && g.live(ch) {
		// a volume's row moves with VolumeProgress instead
		j.Done += core.DownloadWeight
		advance(j)
	}
	c.mu.Unlock()
	c.emit()
}

func (e events) DownloadFailed(ch *grabber.Chapter, err error) {
	c, g := e.c, e.g
	c.mu.Lock()
	g.failedC[ch] = true
	g.trackDownloadFailed(c, ch, err)
	g.stats.failures = append(g.stats.failures, newFailure(g.releaseLabel(ch), err))
	// a volume goes on with its other chapters
	if j := g.byChap[ch]; j != nil && g.bundle == nil {
		j.State = JobFailed
		reason := msg("job.reason.download", map[string]any{"reason": err.Error()})
		if m := messageOf(err); m != nil {
			reason = *m
		}
		j.setReason(reason)
		j.clearStatus()
	}
	c.appendMsgLocked(LogError, msg("log.errorDownload", map[string]any{"label": g.releaseLabel(ch), "reason": err.Error()}))
	c.mu.Unlock()
	c.emit()
}

func (e events) Archived(ch *grabber.Chapter) {
	c, g := e.c, e.g
	c.mu.Lock()
	g.trackArchived(ch)
	if j := g.byChap[ch]; j != nil && g.bundle == nil && j.State != JobFailed {
		j.Done += core.ArchiveWeight
		advance(j)
	}
	c.mu.Unlock()
	c.emit()
}

func (e events) Packed(ch *grabber.Chapter, name string, err error) {
	c, g := e.c, e.g
	c.mu.Lock()
	g.trackPacked(c, ch, err)
	j := g.byChap[ch]
	if err != nil {
		reason := msg("job.reason.packing", map[string]any{"reason": err.Error()})
		g.stats.failures = append(g.stats.failures, windowFailure(g.releaseLabel(ch), reason))
		if j != nil {
			j.State = JobFailed
			j.setReason(reason)
		}
		c.appendMsgLocked(LogError, msg("log.packFailed", map[string]any{"label": g.releaseLabel(ch), "reason": err.Error()}))
	} else {
		g.stats.saved++
		if j != nil {
			j.State = JobDone
			// the skipped pages were never counted, so the bar is exact only now
			j.Done = j.Total
		}
		c.appendMsgLocked(LogInfo, msg("log.saved", map[string]any{"name": name}))
	}
	c.mu.Unlock()
	c.emit()
}

func (e events) Downloaded(ch *grabber.Chapter) {
	c, g := e.c, e.g
	c.mu.Lock()
	g.trackDownloaded(c, ch)
	// the pages were counted as they came in; this only tallies the chapter
	g.stats.saved++
	c.mu.Unlock()
	c.emit()
}

func (e events) BundlePacking() {
	c, g := e.c, e.g
	c.mu.Lock()
	if g.bundle != nil {
		g.bundle.setStatus(msg("job.phase.creatingBundle", map[string]any{"range": g.rng}))
	}
	c.mu.Unlock()
	c.emit()
}

func (e events) BundleArchived(n int) {
	c, g := e.c, e.g
	c.mu.Lock()
	if g.bundle != nil {
		g.bundle.Done += int64(n) * core.ArchiveWeight
	}
	c.mu.Unlock()
	c.emit()
}

func (e events) VolumeStart(v *core.Volume) {
	c, g := e.c, e.g
	c.mu.Lock()
	j := &Job{Number: v.FirstNumber(), Total: volumeScale, State: JobDownloading, Volume: true}
	j.setTitle(g.volumeTitle(v))
	j.setStatus(msg("job.phase.waiting", nil))
	if g.runinfo.Parts {
		// one chapter's parts share its group and language
		j.Tags = g.releaseTags(v.Chapters[0])
	}
	g.jobs = append(g.jobs, j)
	g.byVolume[v] = j
	for _, chap := range v.Chapters {
		g.listedVol[chap] = j
	}
	c.mu.Unlock()
	c.emit()
}

func (e events) VolumeChapter(v *core.Volume, ch *grabber.Chapter) {
	c, g := e.c, e.g
	c.mu.Lock()
	if j := g.byVolume[v]; j != nil {
		g.chapVol[ch] = j
	}
	c.mu.Unlock()
}

func (e events) VolumePacking(v *core.Volume) {
	c, g := e.c, e.g
	c.mu.Lock()
	if j := g.byVolume[v]; j != nil {
		j.State = JobArchiving
		j.setStatus(msg("job.phase.packing", nil))
	}
	c.mu.Unlock()
	c.emit()
}

// volumeScale is the Total of a volume's row, whose Done is VolumeProgress's
// fraction of it
const volumeScale = 10000

func (e events) VolumeProgress(v *core.Volume, fraction float64) {
	c, g := e.c, e.g
	c.mu.Lock()
	// core never reports a volume going back; max keeps the row honest even
	// so, and leaves a row that already ended alone
	if j := g.byVolume[v]; j != nil && j.State != JobDone && j.State != JobFailed && j.State != JobSkipped {
		j.Done = max(j.Done, int64(fraction*volumeScale))
	}
	c.mu.Unlock()
	c.emit()
}

func (e events) VolumePacked(v *core.Volume, name string, err error) {
	c, g := e.c, e.g
	c.mu.Lock()
	j := g.byVolume[v]
	label := v.Label()
	switch {
	case errors.Is(err, context.Canceled):
		// a cancelled run says so in its summary; the row only stops
		if j != nil {
			j.State = JobSkipped
			j.setReason(msg("job.reason.cancelled", nil))
		}
	case errors.Is(err, core.ErrSkippedVolume):
		// its chapters were each counted as skipped already
		if j != nil {
			j.State = JobSkipped
			j.setReasonErr(err)
		}
	case errors.Is(err, core.ErrExists):
		// its file is already there, so none of its chapters was fetched
		g.stats.existing += len(v.Chapters)
		if j != nil {
			j.State = JobSkipped
			j.setReason(msg("job.reason.exists", map[string]any{"name": name}))
		}
		c.appendMsgLocked(LogInfo, msg("log.exists", map[string]any{"name": name}))
	case err != nil:
		g.stats.failures = append(g.stats.failures, newFailure(label, err))
		if j != nil {
			j.State = JobFailed
			j.setReasonErr(err)
		}
		c.appendMsgLocked(LogError, msg("log.errorPacking", map[string]any{"label": label, "reason": err.Error()}))
	default:
		g.stats.volumes++
		if j != nil {
			j.State = JobDone
			j.Done = j.Total
		}
		c.appendMsgLocked(LogInfo, msg("log.saved", map[string]any{"name": name}))
	}
	if j != nil {
		j.clearStatus()
	}
	g.trackVolumePacked(c, v, err)
	c.mu.Unlock()
	c.emit()
}
