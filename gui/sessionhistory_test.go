// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package main

import (
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/elboletaire/manga-downloader/grabber"
)

func TestHistoryRoundTrip(t *testing.T) {
	when := time.Date(2026, 11, 21, 5, 40, 0, 0, time.Local)
	in := []SessionEntry{
		{Title: "Adult One", URL: "https://zenko.online/titles/2779", Adult: true, When: when, Open: true,
			Chapters: []SessionChapter{{Label: "Chapter 1", Done: true}, {Label: "Chapter 2 [uk]"}}},
		{Title: "Plain", URL: "https://example.com/manga/plain", When: when},
	}
	text := string(formatHistory(in))
	for _, want := range []string{
		"title: Adult One\nurl: https://zenko.online/titles/2779\nadult: yes\nwhen: 2026-11-21 05:40\nopen: yes\ndone: Chapter 1\ntodo: Chapter 2 [uk]\n",
		"\ntitle: Plain\nurl: https://example.com/manga/plain\nadult: no\nwhen: 2026-11-21 05:40\nopen: no\n",
	} {
		if !strings.Contains(text, want) {
			t.Errorf("history.txt lacks %q:\n%s", want, text)
		}
	}
	if strings.Contains(text, "{") {
		t.Errorf("history.txt isn't plain key: value lines:\n%s", text)
	}
	out := parseHistory(strings.NewReader(text))
	if !reflect.DeepEqual(out, in) {
		t.Errorf("parsed back\n%+v\nwant\n%+v", out, in)
	}
}

// a file Greg edited by hand: no blank line between two series, a comment,
// an unknown key, other spellings of yes, and a series without a url
func TestParseHistoryTakesHandEdits(t *testing.T) {
	text := `# notes
title: A
url: https://a.example/1
Open: Yes
colour: blue
title: B
url: https://b.example/2
adult: true
done: Chapter 3

title: no url
todo: Chapter 1
`
	got := parseHistory(strings.NewReader(text))
	want := []SessionEntry{
		{Title: "A", URL: "https://a.example/1", Open: true},
		{Title: "B", URL: "https://b.example/2", Adult: true, Chapters: []SessionChapter{{Label: "Chapter 3", Done: true}}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %+v\nwant %+v", got, want)
	}
}

func TestHistoryKeepsTheLast100(t *testing.T) {
	c := NewController(&grabber.Settings{}, nil)
	for i := range 105 {
		c.touchLocked("https://example.com/"+string(rune('a'+i%26))+strings.Repeat("x", i), "t", false)
	}
	h := c.History()
	if len(h) != sessionMax || h[0].URL != "https://example.com/"+string(rune('a'+104%26))+strings.Repeat("x", 104) {
		t.Fatalf("%d entries, first %q", len(h), h[0].URL)
	}
	// touching an entry moves it to the front instead of adding another
	c.touchLocked(h[50].URL, "t", false)
	if h2 := c.History(); len(h2) != sessionMax || h2[0].URL != h[50].URL {
		t.Errorf("touch didn't move the entry to the front")
	}
}

func TestHistoryRecordsDoneAndTodo(t *testing.T) {
	c, _, _ := newTestController(t, false, nil, fakeChapter{number: 1, pages: 2}, fakeChapter{number: 2, pages: 2, fail: map[int]bool{1: true}}, fakeChapter{number: 3, pages: 2})
	path := filepath.Join(t.TempDir(), "history.txt")
	c.SetHistory(path, nil)
	url := "https://example.com/manga/test"
	if err := c.Load(url); err != nil {
		t.Fatal(err)
	}
	if h := c.History(); len(h) != 1 || h[0].URL != url || h[0].Title != "Test Series" || h[0].Open {
		t.Fatalf("after the load, history = %+v", h)
	}
	c.SetAll(true)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, c)

	h := c.History()
	want := []SessionChapter{
		{Label: "Chapter 1", Done: true},
		{Label: "Chapter 2", ID: "2 | Chapter 2 | |"},
		{Label: "Chapter 3", Done: true},
	}
	if len(h) != 1 || !h[0].Open || !reflect.DeepEqual(h[0].Chapters, want) {
		t.Fatalf("history = %+v, want chapters %+v", h, want)
	}
	c.saveHistoryNow()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	// a todo line has its id under it; a done line doesn't
	if !strings.Contains(string(raw), "open: yes\ndone: Chapter 1\ntodo: Chapter 2\ntodo-id: 2 | Chapter 2 | |\ndone: Chapter 3\n") {
		t.Errorf("history.txt =\n%s", raw)
	}
}

func TestRestoredGroupResumesItsTodo(t *testing.T) {
	c, _, _ := newTestController(t, false, nil, chapters(4, 1)...)
	url := "https://example.com/manga/test"
	c.SetHistory("", []SessionEntry{
		{Title: "Test Series", URL: url, Open: true, Chapters: []SessionChapter{{Label: "Chapter 1", Done: true}, {Label: "Chapter 2"}, {Label: "Chapter 4"}}},
		{Title: "Closed", URL: "https://example.com/manga/closed", Chapters: []SessionChapter{{Label: "Chapter 1"}}},
	})
	groups := c.Groups()
	if len(groups) != 1 || !groups[0].Restored || groups[0].URL != url || groups[0].Running {
		t.Fatalf("groups = %+v", groups)
	}
	var states []JobState
	for _, j := range groups[0].Jobs {
		states = append(states, j.State)
	}
	if !reflect.DeepEqual(states, []JobState{JobDone, JobTodo, JobTodo}) {
		t.Errorf("rows = %v", states)
	}

	id := c.ResumeCandidate()
	if id != groups[0].ID {
		t.Fatalf("ResumeCandidate = %d, want %d", id, groups[0].ID)
	}
	got, load, err := c.Resume(id)
	if err != nil || got != url || !load {
		t.Fatalf("Resume = %q, %v, %v", got, load, err)
	}
	if err := c.Load(url); err != nil {
		t.Fatal(err)
	}
	if sel := c.SelectedIndices(); !reflect.DeepEqual(sel, []int{1, 3}) {
		t.Errorf("selected %v, want the to-do chapters [1 3]", sel)
	}
	if c.Running() {
		t.Error("resuming started a download")
	}

	// Download takes the restored group's place
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, c)
	if groups := c.Groups(); len(groups) != 1 || groups[0].Restored {
		t.Errorf("groups after Download = %+v", groups)
	}
	h := c.History()
	want := []SessionChapter{{Label: "Chapter 1", Done: true}, {Label: "Chapter 2", Done: true}, {Label: "Chapter 4", Done: true}}
	if !reflect.DeepEqual(h[0].Chapters, want) {
		t.Errorf("chapters = %+v", h[0].Chapters)
	}
}

func TestClearClosesTheRestoredSeries(t *testing.T) {
	c := NewController(&grabber.Settings{}, nil)
	c.closeBrowser = func() {}
	c.SetHistory("", []SessionEntry{{Title: "A", URL: "https://a.example/1", Open: true, Chapters: []SessionChapter{{Label: "Chapter 1"}}}})
	if err := c.Clear(); err != nil {
		t.Fatal(err)
	}
	if len(c.Groups()) != 0 || c.History()[0].Open {
		t.Errorf("after Clear: groups %+v, history %+v", c.Groups(), c.History())
	}
	c.ClearHistory()
	if len(c.History()) != 0 {
		t.Errorf("ClearHistory left %+v", c.History())
	}
}

// ratedSite is a fake site that rates its title
type ratedSite struct {
	*fakeSite
	age int
}

func (r ratedSite) AgeLimit() int { return r.age }

func TestAdultTitleIsMaskedInTheLog(t *testing.T) {
	c, site, _ := newTestController(t, false, nil, chapters(1, 1)...)
	site.title = "Secret Title"
	c.identify = func(_ string, s *grabber.Settings) (grabber.Site, []error) {
		site.Settings = s
		return ratedSite{site, 18}, nil
	}
	if err := c.Load("https://example.com/manga/test"); err != nil {
		t.Fatal(err)
	}
	if !c.Adult() || !c.History()[0].Adult {
		t.Errorf("Adult() = %v, history %+v", c.Adult(), c.History())
	}
	c.SetAll(true)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, c)
	if !lastGroup(c).Adult {
		t.Error("the group isn't marked adult")
	}
	for _, l := range c.Log() {
		if strings.Contains(l.Text, "Secret Title") {
			t.Errorf("log line shows the adult title: %q", l.Text)
		}
	}
}

func TestSixteenPlusIsNotMasked(t *testing.T) {
	c, site, _ := newTestController(t, false, nil, chapters(1, 1)...)
	c.identify = func(_ string, s *grabber.Settings) (grabber.Site, []error) {
		site.Settings = s
		return ratedSite{site, 16}, nil
	}
	if err := c.Load("https://example.com/manga/test"); err != nil {
		t.Fatal(err)
	}
	if c.Adult() {
		t.Error("a 16+ title is masked")
	}
}

// a todo line keeps its id on the line under it; a done line has none
func TestHistoryRoundTripWithIDs(t *testing.T) {
	in := []SessionEntry{{Title: "T", URL: "https://example.com/manga/t", Open: true, Chapters: []SessionChapter{
		{Label: "Chapter 1", Done: true},
		{Label: "Chapter 2 Old name", ID: "id:abc"},
		{Label: "Chapter 3", ID: "3 | Chapter 3 | |"},
		{Label: "Chapter 4"},
	}}}
	text := string(formatHistory(in))
	if !strings.Contains(text, "done: Chapter 1\ntodo: Chapter 2 Old name\ntodo-id: id:abc\ntodo: Chapter 3\ntodo-id: 3 | Chapter 3 | |\ntodo: Chapter 4\n") {
		t.Errorf("history.txt =\n%s", text)
	}
	if out := parseHistory(strings.NewReader(text)); !reflect.DeepEqual(out, in) {
		t.Errorf("parsed back\n%+v\nwant\n%+v", out, in)
	}
}

// a todo-id line counts only under a todo line that has none yet
func TestParseHistoryTodoIDGoesUnderItsTodo(t *testing.T) {
	text := `title: T
url: https://example.com/manga/t
todo-id: before any chapter
done: Chapter 1
todo-id: under a done line
todo: Chapter 2
todo-id: id:2
todo-id: a second one
`
	got := parseHistory(strings.NewReader(text))
	want := []SessionChapter{{Label: "Chapter 1", Done: true}, {Label: "Chapter 2", ID: "id:2"}}
	if len(got) != 1 || !reflect.DeepEqual(got[0].Chapters, want) {
		t.Errorf("got %+v, want chapters %+v", got, want)
	}
}

// the merge finds a chapter by its id, whatever its label is now, and gives
// an old file's chapter the id the download knows
func TestAddChaptersMatchesByID(t *testing.T) {
	e := SessionEntry{Chapters: []SessionChapter{{Label: "Chapter 12 Old name", ID: "id:12"}, {Label: "Chapter 13"}}}
	e.addChapters([]SessionChapter{{Label: "Chapter 12 New name", Done: true, ID: "id:12"}, {Label: "Chapter 13", ID: "id:13"}})
	// a done chapter keeps no id, as the file has none for it
	want := []SessionChapter{{Label: "Chapter 12 Old name", Done: true}, {Label: "Chapter 13", ID: "id:13"}}
	if !reflect.DeepEqual(e.Chapters, want) {
		t.Errorf("got %+v\nwant %+v", e.Chapters, want)
	}
}

// a chapter the site renamed since the last session is still found by its id:
// Resume selects it, and so does Restart
func TestResumeFindsARenamedChapterByID(t *testing.T) {
	url := "https://example.com/manga/test"
	history := []SessionEntry{{Title: "Test Series", URL: url, Open: true, Chapters: []SessionChapter{
		{Label: "Chapter 11", Done: true},
		{Label: "Chapter 12 Old name", ID: "id:abc"},
	}}}
	listed := []fakeChapter{{number: 11, pages: 1, id: "eleven", title: "Eleven"}, {number: 12, pages: 1, id: "abc", title: "New name"}}

	c, _, _ := newTestController(t, false, nil, listed...)
	c.SetHistory("", history)
	got, load, err := c.Resume(c.ResumeCandidate())
	if err != nil || got != url || !load {
		t.Fatalf("Resume = %q, %v, %v", got, load, err)
	}
	if err := c.Load(url); err != nil {
		t.Fatal(err)
	}
	if sel := c.SelectedIndices(); !slices.Equal(sel, []int{1}) {
		t.Errorf("Resume selected %v, want the renamed chapter [1]", sel)
	}

	c2, _, _ := newTestController(t, false, nil, listed...)
	c2.SetHistory("", history)
	g := c2.Groups()[0]
	if _, _, err := c2.Restart(g.ID, ""); err != nil {
		t.Fatal(err)
	}
	if err := c2.Load(url); err != nil {
		t.Fatal(err)
	}
	waitIdle(t, c2)
	if h := c2.History(); len(h) == 0 || len(h[0].Chapters) != 2 || !h[0].Chapters[1].Done {
		t.Errorf("Restart didn't download the renamed chapter: history %+v", h)
	}
}

// Clear history sticks after a download: the saved series isn't written back
// by the next save, though the file keeps its time only to the minute
func TestClearHistoryAfterADownloadSticks(t *testing.T) {
	c, _, _ := newTestController(t, false, nil, fakeChapter{number: 1, pages: 1}, fakeChapter{number: 2, pages: 2, fail: map[int]bool{1: true}})
	path := filepath.Join(t.TempDir(), "history.txt")
	c.SetHistory(path, nil)
	if err := c.Load("https://example.com/manga/test"); err != nil {
		t.Fatal(err)
	}
	c.SetAll(true)
	if err := c.Start(); err != nil {
		t.Fatal(err)
	}
	waitFinished(t, c)
	c.saveHistoryNow()
	if n := len(loadHistory(path)); n != 1 {
		t.Fatalf("history.txt has %d series before the clear, want 1", n)
	}
	c.ClearHistory()
	c.saveHistoryNow()
	if h := c.History(); len(h) != 0 {
		t.Errorf("after the clear and a save, history = %+v", h)
	}
	if h := loadHistory(path); len(h) != 0 {
		t.Errorf("after the clear and a save, history.txt has %+v", h)
	}
}

// chapters sharing a title are told apart by their ids: Resume and Restart
// take the to-do ones, each by its own id, and leave the done one alone
func TestResumeTellsSameTitlesApartByID(t *testing.T) {
	url := "https://example.com/manga/test"
	history := []SessionEntry{{Title: "Test Series", URL: url, Open: true, Chapters: []SessionChapter{
		{Label: "Special", Done: true},
		{Label: "Special", ID: "id:two"},
		{Label: "Special", ID: "id:three"},
	}}}
	listed := []fakeChapter{
		{number: 1, pages: 1, id: "one", title: "Special"},
		{number: 2, pages: 1, id: "two", title: "Special"},
		{number: 3, pages: 1, id: "three", title: "Special"},
	}

	c, _, _ := newTestController(t, false, nil, listed...)
	c.SetHistory("", history)
	if _, _, err := c.Resume(c.ResumeCandidate()); err != nil {
		t.Fatal(err)
	}
	if err := c.Load(url); err != nil {
		t.Fatal(err)
	}
	if sel := c.SelectedIndices(); !slices.Equal(sel, []int{1, 2}) {
		t.Errorf("Resume selected %v, want the two to-do chapters [1 2]", sel)
	}

	c2, _, _ := newTestController(t, false, nil, listed...)
	c2.SetHistory("", history)
	c2.mu.Lock()
	_, labels, ids := c2.restartTargetsLocked(c2.groups[0], "")
	c2.mu.Unlock()
	if len(labels) != 0 || ids["id:two"] != "Special" || ids["id:three"] != "Special" || len(ids) != 2 {
		t.Errorf("Restart targets labels %v, ids %v; want no labels and both ids", labels, ids)
	}
}

// a to-do chapter whose id the listing no longer has is still found by its
// label, as before history.txt kept ids
func TestResumeFallsBackToTheLabelOfAVanishedID(t *testing.T) {
	url := "https://example.com/manga/test"
	history := []SessionEntry{{Title: "Test Series", URL: url, Open: true, Chapters: []SessionChapter{
		{Label: "Chapter 1", Done: true},
		{Label: "Chapter 2", ID: "id:gone"},
	}}}
	c, _, _ := newTestController(t, false, nil, fakeChapter{number: 1, pages: 1}, fakeChapter{number: 2, pages: 1})
	c.SetHistory("", history)
	if _, _, err := c.Resume(c.ResumeCandidate()); err != nil {
		t.Fatal(err)
	}
	if err := c.Load(url); err != nil {
		t.Fatal(err)
	}
	if sel := c.SelectedIndices(); !slices.Equal(sel, []int{1}) {
		t.Errorf("Resume selected %v, want chapter 2 by its label [1]", sel)
	}
}

// the clock button's Clear empties the URL box's history.json too, and a
// Clear with none there is fine
func TestClearHistoryClearsTheURLHistory(t *testing.T) {
	a, _, prefs := newTestApp(t, 2)
	if err := a.Load("https://example.com/manga/test"); err != nil {
		t.Fatal(err)
	}
	waitUntil(t, "the load", func() bool { return !a.State().Loading })
	if got := a.History(); len(got) != 1 {
		t.Fatalf("history.json before Clear = %+v, want one entry", got)
	}

	a.ClearHistory()

	if got := a.History(); len(got) != 0 {
		t.Errorf("history.json after Clear = %+v, want empty", got)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(prefs), "history.json")); !os.IsNotExist(err) {
		t.Errorf("history.json still there: %v", err)
	}
	a.ClearHistory()
	for _, l := range a.Log() {
		if strings.Contains(l.Text, "history") {
			t.Errorf("a second Clear logged %q", l.Text)
		}
	}
}
