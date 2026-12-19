// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

import (
	"strings"
	"testing"
)

// The library adds each downloaded series of the history once, never one
// only loaded, nor one it holds already, and never again once removed
func TestLibraryFollowsDownloadedSeries(t *testing.T) {
	a := newLibraryApp(t, "series:\n  - url: https://held.example/s/\n    language: es\n")
	done := []HistoryChapter{{Label: "Chapter 1", Done: true}}
	a.ctrl.SetHistory("", []HistoryEntry{
		{Title: "Saved", URL: "https://saved.example/s", Chapters: done},
		{Title: "Loaded", URL: "https://loaded.example/s", Chapters: []HistoryChapter{{Label: "Chapter 1"}}},
		{Title: "Held", URL: "HTTPS://HELD.example/s", Chapters: done},
		{Title: "Removed", URL: "https://removed.example/s", Chapters: done, Library: true},
	})

	dto := a.Library()
	var urls []string
	for _, e := range dto.Entries {
		urls = append(urls, e.URL)
	}
	if got := strings.Join(urls, " "); got != "https://held.example/s/ https://saved.example/s" {
		t.Errorf("library = %s, want the held series and the saved one", got)
	}
	marks := map[string]bool{}
	for _, e := range a.ctrl.History() {
		marks[e.Title] = e.Library
	}
	want := map[string]bool{"Saved": true, "Loaded": false, "Held": true, "Removed": true}
	for k, v := range want {
		if marks[k] != v {
			t.Errorf("history %s marked %v, want %v", k, marks[k], v)
		}
	}

	// removed from the library, it isn't added back
	id := libraryIDs(dto)["https://saved.example/s"]
	if _, err := a.RemoveLibraryEntry(id); err != nil {
		t.Fatal(err)
	}
	if n := len(a.CheckLibrary().Entries); n != 1 {
		t.Errorf("after the removal the library has %d series, want 1", n)
	}
}

func TestHistoryKeepsLibraryMark(t *testing.T) {
	in := []HistoryEntry{{Title: "A", URL: "https://a.example/1", Library: true}, {Title: "B", URL: "https://b.example/2"}}
	out := parseHistory(strings.NewReader(string(formatHistory(in))))
	if len(out) != 2 || !out[0].Library || out[1].Library {
		t.Errorf("parsed %+v, want A marked and B not", out)
	}
	if strings.Count(string(formatHistory(in)), "library: yes") != 1 {
		t.Error("the mark is written for every series, want only A")
	}
}
