// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

import (
	"strings"

	"github.com/elboletaire/manga-downloader/grabber"
)

// followDownloaded adds to the library every series the history says a
// download saved chapters of, and that the library doesn't hold yet (fork:
// Greg, 2026-12-18, "library should 'find' series that have been downloaded
// and follow them"). A folder on disk doesn't say which site it came from, so
// the history's URL is what's followed. Each series is added once: its
// history entry is marked, so one removed from the library stays removed. It
// does nothing while the library updates or can't be read, and returns how
// many series it added.
func (a *App) followDownloaded() int {
	lib := a.ctrl.lib
	if lib.updating() {
		return 0
	}
	view := lib.snapshot()
	if view.Path == "" || view.Error != nil {
		return 0
	}
	held := map[string]bool{}
	for _, e := range view.Entries {
		held[followKey(e.URL)] = true
	}

	added := 0
	var marked []string
	for _, e := range a.ctrl.History() {
		if e.Library || !downloadedAny(e) {
			continue
		}
		if held[followKey(e.URL)] {
			marked = append(marked, e.URL)
			continue
		}
		_, id, err := a.addEntry(e.URL, grabber.Settings{})
		if err != nil {
			// tried again at the next look, unless it's there now
			if lib.updating() {
				break
			}
			continue
		}
		held[followKey(e.URL)] = true
		marked = append(marked, e.URL)
		a.ctrl.queueProbe(id)
		added++
	}
	if len(marked) > 0 {
		a.ctrl.markFollowed(marked)
	}

	return added
}

// downloadedAny is whether a download saved any chapter of e
func downloadedAny(e HistoryEntry) bool {
	for _, ch := range e.Chapters {
		if ch.Done {
			return true
		}
	}

	return false
}

// followKey is a URL as followDownloaded compares it: trimmed, without a
// trailing slash, the scheme and host in lower case
func followKey(raw string) string {
	s := strings.TrimRight(strings.TrimSpace(raw), "/")
	if i := strings.Index(s, "://"); i >= 0 {
		if j := strings.IndexByte(s[i+3:], '/'); j >= 0 {
			return strings.ToLower(s[:i+3+j]) + s[i+3+j:]
		}
		return strings.ToLower(s)
	}

	return s
}

// markFollowed marks the history entries of urls as followed and saves the
// history
func (c *Controller) markFollowed(urls []string) {
	set := map[string]bool{}
	for _, u := range urls {
		set[u] = true
	}
	c.mu.Lock()
	for i := range c.history {
		if set[c.history[i].URL] {
			c.history[i].Library = true
		}
	}
	c.mu.Unlock()
	c.kickHistory()
}
