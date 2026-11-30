// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

import (
	"bufio"
	"bytes"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/elboletaire/manga-downloader/core"
	"github.com/elboletaire/manga-downloader/grabber"
)

// sessionMax is how many series history.txt keeps, newest first
const sessionMax = 100

// historyTime is how history.txt writes a time, in local time
const historyTime = "2006-01-02 15:04"

// SessionEntry is one series in history.txt: the series loaded or downloaded,
// and what the Activity pane showed of it
type SessionEntry struct {
	Title string
	URL   string
	// Adult is set when the site rates the title 18+ (grabber.AgeRated), so
	// the window masks it
	Adult bool
	When  time.Time
	// Open is set while the series has a group in the Activity pane; the
	// next launch shows it there again
	Open bool
	// Library is set when its last download was a Library tab update, so
	// the next launch sends its Restart through the library, with its
	// entry's settings, and doesn't ready it for Download
	Library bool
	// Chapters are the series' chapters a download took, in the order they
	// were added, by their row's label
	Chapters []SessionChapter
}

// SessionChapter is a chapter of a SessionEntry: its label as the Activity
// pane names it (title and tags), and whether its file was saved
type SessionChapter struct {
	Label string
	Done  bool
	// ID is a to-do chapter's historyID, which a rename of the chapter on
	// the site doesn't change; "" once it's done, as history.txt writes it
	// only under a todo line (so the history matches the file, see
	// mergeHistory), and in a file written before it was kept
	ID string
}

// historyID is chapKey as history.txt writes it: one line, no control characters
func historyID(f grabber.Filterable) string {
	return oneLine(strings.ReplaceAll(chapKey(f), "\x00", " | "))
}

// Todo counts the chapters not saved yet
func (e SessionEntry) Todo() int {
	n := 0
	for _, ch := range e.Chapters {
		if !ch.Done {
			n++
		}
	}
	return n
}

// addChapters merges a download's chapters in: a chapter already listed keeps
// its place and stays done once it was, a new one is added at the end. A
// chapter is matched by its ID when both sides have one, else by its label,
// and keeps its ID only while it's to do.
func (e *SessionEntry) addChapters(chapters []SessionChapter) {
	at, atID := map[string]int{}, map[string]int{}
	for i, ch := range e.Chapters {
		at[ch.Label] = i
		if ch.ID != "" {
			atID[ch.ID] = i
		}
	}
	for _, ch := range chapters {
		i, ok := atID[ch.ID]
		if ch.ID == "" || !ok {
			i, ok = at[ch.Label]
			ok = ok && (e.Chapters[i].ID == "" || ch.ID == "")
		}
		if ok {
			e.Chapters[i].Done = e.Chapters[i].Done || ch.Done
			if e.Chapters[i].Done {
				e.Chapters[i].ID = ""
			} else if e.Chapters[i].ID == "" && ch.ID != "" {
				e.Chapters[i].ID = ch.ID
				atID[ch.ID] = i
			}
			continue
		}
		if ch.Done {
			ch.ID = ""
		}
		at[ch.Label] = len(e.Chapters)
		if ch.ID != "" {
			atID[ch.ID] = len(e.Chapters)
		}
		e.Chapters = append(e.Chapters, ch)
	}
}

// historySite is the site's home page of a series URL, "" when it has none
func historySite(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" {
		return ""
	}
	return u.Scheme + "://" + u.Host + "/"
}

// sessionPath is history.txt, next to gui.json
func sessionPath(prefsPath string) string {
	return filepath.Join(filepath.Dir(prefsPath), "history.txt")
}

const historyHeader = `# Manga Downloader history: the series you loaded or downloaded, newest first.
# The app keeps the last 100 and rewrites this file as it runs, so edit it with the app closed.
# open: yes shows the series in the Activity pane again at the next start.
# library: yes marks a series the Library tab updated last; its restart goes through the library.
# done and todo are its chapters, one per line, as the Activity pane names them;
# todo-id under a todo line is the chapter's id, which finds it when the site renames it.
`

// formatHistory writes entries as history.txt: plain "key: value" lines, a
// blank line between series
func formatHistory(entries []SessionEntry) []byte {
	var b bytes.Buffer
	b.WriteString(historyHeader)
	yesNo := map[bool]string{true: "yes", false: "no"}
	for _, e := range entries {
		b.WriteString("\n")
		b.WriteString("title: " + oneLine(e.Title) + "\n")
		b.WriteString("url: " + oneLine(e.URL) + "\n")
		b.WriteString("adult: " + yesNo[e.Adult] + "\n")
		if !e.When.IsZero() {
			b.WriteString("when: " + e.When.Local().Format(historyTime) + "\n")
		}
		b.WriteString("open: " + yesNo[e.Open] + "\n")
		if e.Library {
			b.WriteString("library: yes\n")
		}
		for _, ch := range e.Chapters {
			key := "todo"
			if ch.Done {
				key = "done"
			}
			b.WriteString(key + ": " + oneLine(ch.Label) + "\n")
			if !ch.Done && ch.ID != "" {
				b.WriteString("todo-id: " + oneLine(ch.ID) + "\n")
			}
		}
	}
	return b.Bytes()
}

// oneLine keeps a value on its line
func oneLine(s string) string {
	return strings.Join(strings.Fields(strings.NewReplacer("\r", " ", "\n", " ").Replace(s)), " ")
}

// parseHistory reads history.txt. A "title:" line or a blank line starts a
// series; lines starting with # and unknown keys are ignored, and a series
// without a url is dropped.
func parseHistory(r io.Reader) []SessionEntry {
	var out []SessionEntry
	var cur *SessionEntry
	flush := func() {
		if cur != nil && cur.URL != "" && len(out) < sessionMax {
			out = append(out, *cur)
		}
		cur = nil
	}
	sc := bufio.NewScanner(r)
	sc.Buffer(make([]byte, 0, 64*1024), 1024*1024)
	for sc.Scan() {
		line := strings.TrimSpace(sc.Text())
		if line == "" {
			flush()
			continue
		}
		if strings.HasPrefix(line, "#") {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok {
			continue
		}
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.TrimSpace(value)
		if key == "title" && cur != nil && (cur.Title != "" || cur.URL != "") {
			flush()
		}
		if cur == nil {
			cur = &SessionEntry{}
		}
		switch key {
		case "title":
			cur.Title = value
		case "url":
			cur.URL = value
		case "adult":
			cur.Adult = isYes(value)
		case "when":
			if t, err := time.ParseInLocation(historyTime, value, time.Local); err == nil {
				cur.When = t
			}
		case "open":
			cur.Open = isYes(value)
		case "library":
			cur.Library = isYes(value)
		case "done", "todo":
			if value != "" {
				cur.Chapters = append(cur.Chapters, SessionChapter{Label: value, Done: key == "done"})
			}
		case "todo-id":
			// the id of the todo line just above it, once
			if n := len(cur.Chapters); n > 0 && value != "" && !cur.Chapters[n-1].Done && cur.Chapters[n-1].ID == "" {
				cur.Chapters[n-1].ID = value
			}
		}
	}
	flush()
	return out
}

func isYes(s string) bool {
	switch strings.ToLower(s) {
	case "yes", "y", "true", "1", "on":
		return true
	}
	return false
}

// loadHistory reads history.txt at path; a missing or unreadable file is an
// empty history
func loadHistory(path string) []SessionEntry {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	return parseHistory(f)
}

// saveHistory writes entries to path atomically, as saveOptions writes gui.json
func saveHistory(path string, entries []SessionEntry) error {
	if err := os.MkdirAll(filepath.Dir(path), 0700); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed

	if _, err := tmp.Write(formatHistory(entries)); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Sync(); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// adultMask is what the log writes for the title of a series the site rates
// 18+; the window masks the titles it shows itself, and reveals them on a click
const adultMask = "[Adult Title]"

// addAdultTitleLocked has the log mask title from now on. The caller holds c.mu.
func (c *Controller) addAdultTitleLocked(title string) {
	if strings.TrimSpace(title) == "" {
		return
	}
	if c.adultTitles == nil {
		c.adultTitles = map[string]bool{}
	}
	c.adultTitles[title] = true
}

// maskLineLocked replaces the adult titles in a log line, its text and its
// message's arguments, with adultMask: file and folder names carry the title
// too. The caller holds c.mu.
func (c *Controller) maskLineLocked(line LogLine) LogLine {
	if len(c.adultTitles) == 0 {
		return line
	}
	mask := func(s string) string {
		for title := range c.adultTitles {
			s = strings.ReplaceAll(s, title, adultMask)
		}
		return s
	}
	line.Text = mask(line.Text)
	if line.Msg != nil {
		m := *line.Msg
		m.Text = mask(m.Text)
		if m.Args != nil {
			args := make(map[string]any, len(m.Args))
			for k, v := range m.Args {
				if s, ok := v.(string); ok {
					v = mask(s)
				}
				args[k] = v
			}
			m.Args = args
		}
		line.Msg = &m
	}
	return line
}

// SetHistory gives the controller history.txt's entries and the path it saves
// them to ("" for nowhere), puts the series that were in the Activity pane
// back there, and starts the saver. Call it once, before the window opens.
func (c *Controller) SetHistory(path string, entries []SessionEntry) {
	c.mu.Lock()
	c.history = entries
	c.histBase = copyHistory(entries)
	c.sessionPath = path
	c.restoreLocked()
	c.mu.Unlock()
	if path == "" {
		return
	}
	c.histKick = make(chan struct{}, 1)
	go func() {
		for range c.histKick {
			c.saveHistoryNow()
			// the saves of a run's chapters coalesce into one a second
			time.Sleep(time.Second)
		}
	}()
}

// restoreLocked adds a group for each open series of the history, oldest
// first as groups start: its saved chapters done, the others to do. The
// caller holds c.mu.
func (c *Controller) restoreLocked() {
	for i := len(c.history) - 1; i >= 0; i-- {
		e := c.history[i]
		if !e.Open {
			continue
		}
		g := newGroup()
		c.lastID++
		g.id = c.lastID
		g.title, g.url, g.adult, g.restored, g.fromLibrary = e.Title, e.URL, e.Adult, true, e.Library
		g.todoIDs = map[*Job]string{}
		if e.Adult {
			c.addAdultTitleLocked(e.Title)
		}
		for n, ch := range e.Chapters {
			j := &Job{Title: ch.Label, Number: float64(n), State: JobTodo, Key: "todo:" + ch.Label}
			if ch.Done {
				j.State = JobDone
				j.Total, j.Done = 1, 1
			} else {
				j.setReason(msg("job.reason.todo", nil))
				if ch.ID != "" {
					g.todoIDs[j] = ch.ID
				}
			}
			g.jobs = append(g.jobs, j)
		}
		g.runinfo = RunInfo{Chapters: len(e.Chapters), Rows: len(e.Chapters)}
		c.groups = append(c.groups, g)
	}
}

// dropRestoredLocked forgets the restored groups of url, which a new
// download of the series takes the place of. The caller holds c.mu.
func (c *Controller) dropRestoredLocked(url string) {
	kept := c.groups[:0]
	for _, g := range c.groups {
		if !(g.restored && g.url == url) {
			kept = append(kept, g)
		}
	}
	clear(c.groups[len(kept):])
	c.groups = kept
}

// closeHistoryLocked marks the series without a group in the Activity pane
// as closed, so the next launch doesn't show them. The caller holds c.mu.
func (c *Controller) closeHistoryLocked() {
	open := map[string]bool{}
	for _, g := range c.groups {
		open[g.url] = true
	}
	for i := range c.history {
		if !open[c.history[i].URL] {
			c.history[i].Open = false
		}
	}
}

// touchLocked returns the history's entry of url, moved to the front (added
// when there's none) with the title, rating and time updated. The history
// keeps sessionMax entries. The caller holds c.mu.
func (c *Controller) touchLocked(url, title string, adult bool) *SessionEntry {
	e := SessionEntry{URL: url}
	for i := range c.history {
		if c.history[i].URL == url {
			e = c.history[i]
			c.history = append(c.history[:i], c.history[i+1:]...)
			break
		}
	}
	e.Title, e.Adult, e.When = title, adult, time.Now()
	c.history = append([]SessionEntry{e}, c.history...)
	if len(c.history) > sessionMax {
		c.history = c.history[:sessionMax]
	}
	return &c.history[0]
}

// recordGroupLocked writes group g's chapters, done or to do, into its
// series' history entry and marks it open. A restored group is already
// there. The caller holds c.mu.
func (c *Controller) recordGroupLocked(g *group) {
	if g.restored || g.url == "" {
		return
	}
	var chapters []SessionChapter
	for _, chap := range g.chapters {
		label := grabber.ChapterLabel(chap) + g.releaseTags(chap)
		chapters = append(chapters, SessionChapter{Label: label, Done: g.done[chapKey(chap)], ID: historyID(chap)})
	}
	e := c.touchLocked(g.url, g.title, g.adult)
	e.Open, e.Library = true, g.lib != nil
	e.addChapters(chapters)
}

// markDone records chapter ch, fetched or listed, as saved. The caller holds c.mu.
func (g *group) markDone(ch *grabber.Chapter) {
	g.done[g.keyOf(ch)] = true
}

// keyOf is the chapKey of chapter ch, fetched or listed: a fetched one is
// known by its listing entry, as its title can differ. The caller holds c.mu.
func (g *group) keyOf(ch *grabber.Chapter) string {
	if listed := g.listedOf[ch]; listed != nil {
		return chapKey(listed)
	}
	return chapKey(ch)
}

// markVolumeDone records the chapters of volume v as saved. The caller holds c.mu.
func (g *group) markVolumeDone(v *core.Volume) {
	for _, chap := range v.Chapters {
		g.done[chapKey(chap)] = true
	}
}

// kickHistory asks the saver for a save of the history, without waiting
func (c *Controller) kickHistory() {
	if c.histKick == nil {
		return
	}
	select {
	case c.histKick <- struct{}{}:
	default:
	}
}

// saveHistoryNow writes the history to history.txt, merged with what the
// file has now, which another copy of the app may have written (see
// mergeHistory); the merged history becomes this copy's too. Saves run one at
// a time.
func (c *Controller) saveHistoryNow() {
	c.histSave.Lock()
	defer c.histSave.Unlock()
	c.mu.Lock()
	path := c.sessionPath
	c.mu.Unlock()
	if path == "" {
		return
	}
	disk := loadHistory(path)
	c.mu.Lock()
	c.history = mergeHistory(c.histBase, c.history, disk)
	entries := copyHistory(c.history)
	c.mu.Unlock()
	if err := saveHistory(path, entries); err != nil {
		c.addMsg(LogWarn, msg("log.historyFailed", map[string]any{"reason": err.Error()}))
		return
	}
	c.mu.Lock()
	c.histBase = entries
	c.mu.Unlock()
}

// History returns a copy of the history, newest first
func (c *Controller) History() []SessionEntry {
	c.mu.Lock()
	defer c.mu.Unlock()
	out := make([]SessionEntry, len(c.history))
	for i, e := range c.history {
		e.Chapters = append([]SessionChapter(nil), e.Chapters...)
		out[i] = e
	}
	return out
}

// ClearHistory forgets every series of the history, and with them what the
// next launch would show in the Activity pane
func (c *Controller) ClearHistory() {
	c.mu.Lock()
	c.history = nil
	c.mu.Unlock()
	c.kickHistory()
	c.emit()
}

// Resume readies restored group id's to-do chapters for Download: they're
// selected once its series is loaded. It returns the URL to load, and
// whether a load is needed; with the series loaded already, they're
// selected now.
func (c *Controller) Resume(id int) (url string, load bool, err error) {
	c.mu.Lock()
	defer func() {
		c.mu.Unlock()
		c.emit()
	}()
	var g *group
	for _, cand := range c.groups {
		if cand.id == id && cand.restored {
			g = cand
		}
	}
	if g == nil {
		return "", false, uiErr("errors.noSuchGroup", nil, nil)
	}
	if c.loading {
		return "", false, errBusy
	}
	c.resumeURL = g.url
	c.resumeTodo, c.resumeIDs = map[string]bool{}, map[string]string{}
	c.resumeKeys, c.resumeStart = nil, false
	for _, j := range g.jobs {
		if j.State == JobTodo {
			// by its id when history.txt kept it, else by its label
			if id := g.todoIDs[j]; id != "" {
				c.resumeIDs[id] = j.Title
			} else {
				c.resumeTodo[j.Title] = true
			}
		}
	}
	if c.series != nil && c.url == g.url && !c.filtersChanged() {
		c.applyResumeLocked(g.url)
		return g.url, false, nil
	}
	return g.url, true, nil
}

// ResumeCandidate is the restored group a launch readies for Download: the
// last one with chapters to do, 0 when there's none
func (c *Controller) ResumeCandidate() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	for i := len(c.groups) - 1; i >= 0; i-- {
		g := c.groups[i]
		// a library update's series is the library's to update, with its
		// entry's settings, not the window's to download
		if !g.restored || g.fromLibrary {
			continue
		}
		for _, j := range g.jobs {
			if j.State == JobTodo {
				return g.id
			}
		}
	}
	return 0
}

// applyResumeLocked selects the to-do chapters Resume readied, when url is
// the series they're of. The caller holds c.mu.
func (c *Controller) applyResumeLocked(url string) {
	if c.resumeURL != url || c.series == nil {
		return
	}
	// a restart downloads its chapters alone
	if c.resumeStart {
		clear(c.selected)
	}
	// a to-do chapter is found by its id; one whose id the listing no longer
	// has, by its label
	listed := map[string]bool{}
	for _, chap := range c.series.Chapters {
		listed[historyID(chap)] = true
	}
	if c.resumeTodo == nil {
		c.resumeTodo = map[string]bool{}
	}
	for id, label := range c.resumeIDs {
		if !listed[id] {
			c.resumeTodo[label] = true
		}
	}
	for i, chap := range c.series.Chapters {
		label := grabber.ChapterLabel(chap) + core.ReleaseTags(chap, c.hasDuplicates, c.hasGroupDuplicates)
		_, byID := c.resumeIDs[historyID(chap)]
		if (c.resumeTodo[label] || c.resumeKeys[chapKey(chap)] || byID) && c.selectable(i) {
			c.selected[i] = true
		}
	}
	c.selGen++
	c.startPending = c.resumeStart
	c.resumeURL, c.resumeTodo, c.resumeKeys, c.resumeIDs, c.resumeStart = "", nil, nil, nil, false
}
