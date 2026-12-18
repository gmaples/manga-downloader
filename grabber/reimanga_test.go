// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
)

// reimangaSeriesPage is a series page cut down from reimanga.net's Dr. Stone
// (2026-12-18): the JSON-LD title, the manga record's rawkuma_url and three
// rows, one with a "Vol.1" tag and an extra numbered 0.232
const reimangaSeriesPage = `<!DOCTYPE html><html lang="en"><head>
<script type="application/ld+json">{"@context":"https://schema.org","@type":"ComicSeries","name":"Dr. Stone"}</script>
</head><body><h1 class="text-lg font-bold">Dr. Stone</h1>
<script>self.__next_f.push([1,"{\"manga\":{\"id\":999,\"rawkuma_url\":null}}"])</script>
<a class="bg-blue-600" href="/manga/dr-stone-apc5f-999/2786703">Read latest</a>
<a id="chapter-2786703" class="flex" href="/manga/dr-stone-apc5f-999/2786703"><span class="text-sm text-white">Chapter <!-- -->234<span class="ml-2 text-gray-400">- <!-- -->Chapter 234</span></span><span class="text-gray-500 text-xs">7mo ago</span></a>
<a id="chapter-2786702" class="flex" href="/manga/dr-stone-apc5f-999/2786702"><span class="text-sm text-white">Chapter <!-- -->0.232<span class="ml-2 text-gray-400">- <!-- -->Extra.232.1</span></span><span class="text-gray-500 text-xs">7mo ago</span></a>
<a id="chapter-635491" class="flex" href="/manga/dr-stone-apc5f-999/635491"><span class="text-sm text-white"><span class="mr-1.5 text-blue-400">Vol.<!-- -->1</span>Chapter <!-- -->1<span class="ml-2 text-gray-400">- <!-- -->Chapter 1 : Stone World</span></span><span class="text-gray-500 text-xs">7mo ago</span></a>
</body></html>`

// reimangaChapterPage is a chapter page as served: the handoff view and the
// nonce, no images
const reimangaChapterPage = `<!DOCTYPE html><html lang="en"><body>
<script>self.__next_f.push([1,"14:I[9172,[],\"ChapterHandoffView\"]\n5:[\"$\",\"$L15\",null,{\"chapter\":{\"mangaId\":999,\"chapterId\":2786703},\"readerNonce\":\"NONCE-1_x\",\"handoffLevel\":\"members\"}]\n"])</script>
</body></html>`

// reimangaReaderPage builds a reader page's payload, escaped as the RSC
// script writes it
func reimangaReaderPage(images, pack string) string {
	payload := `{"chapter":{"id":2786703},"images":` + images
	if pack != "" {
		payload += `,"pack":` + pack
	}
	payload += `,"chapters":[{"id":2786702,"images":[]}]}`
	return `<html><body><img src="data:image/gif;base64,R0lGOD" data-page-placeholder=""/>` +
		`<script>self.__next_f.push([1,"5:` + strings.ReplaceAll(payload, `"`, `\"`) + `"])</script></body></html>`
}

func TestReiMangaRows(t *testing.T) {
	server := reimangaServer(t, nil)
	r := NewReiManga(&Grabber{URL: server.URL + "/manga/dr-stone-apc5f-999/2786703", Settings: &Settings{}})

	title, err := r.FetchTitle()
	if err != nil || title != "Dr. Stone" {
		t.Fatalf("FetchTitle() = %q, %v, want Dr. Stone", title, err)
	}
	chapters, errs := r.FetchChapters()
	if len(errs) > 0 {
		t.Fatalf("FetchChapters() errors: %v", errs)
	}
	type row struct {
		Number float64
		Volume int
		Title  string
		ID     string
		Lang   string
	}
	var got []row
	for _, c := range chapters {
		rc := c.(*ReiMangaChapter)
		got = append(got, row{rc.Number, rc.Volume, rc.Title, rc.ID, rc.Language})
		if rc.URL != server.URL+rc.ID {
			t.Errorf("chapter %s URL = %s", rc.ID, rc.URL)
		}
	}
	want := []row{
		{234, 0, "Chapter 234", "/manga/dr-stone-apc5f-999/2786703", "en"},
		{0.232, 0, "Extra.232.1", "/manga/dr-stone-apc5f-999/2786702", "en"},
		{1, 1, "Chapter 1 : Stone World", "/manga/dr-stone-apc5f-999/635491", "en"},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("chapters = %+v\nwant %+v", got, want)
	}
	if id := r.LinkedID(); id != "/manga/dr-stone-apc5f-999/2786703" {
		t.Errorf("LinkedID() = %q", id)
	}
	series := NewReiManga(&Grabber{URL: server.URL + "/manga/dr-stone-apc5f-999", Settings: &Settings{}})
	if id := series.LinkedID(); id != "" {
		t.Errorf("series LinkedID() = %q, want none", id)
	}
}

func TestReiMangaIdentify(t *testing.T) {
	server := reimangaServer(t, nil)
	for _, path := range []string{"/manga/dr-stone-apc5f-999", "/manga/dr-stone-apc5f-999/2786703"} {
		site, errs := NewSite(server.URL+path, &Settings{})
		if _, ok := site.(*ReiManga); !ok {
			t.Errorf("NewSite(%s) = %T, %v, want *ReiManga", path, site, errs)
		}
	}
	r := &ReiManga{Grabber: &Grabber{URL: server.URL + "/other/999"}}
	if ok, _ := r.Test(); ok {
		t.Error("Test() matched a path that isn't a series or chapter")
	}
}

// reimangaServer serves the series and chapter pages, the ticket api (which
// checks the request) and the reader, which serves reader
func reimangaServer(t *testing.T, reader *string) *httptest.Server {
	t.Helper()
	mux := http.NewServeMux()
	mux.HandleFunc("/manga/dr-stone-apc5f-999", func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, reimangaSeriesPage)
	})
	mux.HandleFunc("/manga/dr-stone-apc5f-999/", func(w http.ResponseWriter, _ *http.Request) {
		io.WriteString(w, reimangaChapterPage)
	})
	var server *httptest.Server
	mux.HandleFunc("/api/reader/ticket", func(w http.ResponseWriter, req *http.Request) {
		var body map[string]any
		if req.Method != "POST" || req.Header.Get("Content-Type") != "application/json" ||
			json.NewDecoder(req.Body).Decode(&body) != nil {
			http.Error(w, "bad request", 400)
			return
		}
		want := map[string]any{"chapterId": 2786703.0, "mangaId": 999.0, "nonce": "NONCE-1_x", "src": "reader"}
		if !reflect.DeepEqual(body, want) {
			t.Errorf("ticket body = %v, want %v", body, want)
		}
		fmt.Fprintf(w, `{"url":"%s/r?d=TICKET"}`, server.URL)
	})
	mux.HandleFunc("/r", func(w http.ResponseWriter, req *http.Request) {
		if req.URL.Query().Get("d") != "TICKET" || reader == nil {
			http.NotFound(w, req)
			return
		}
		io.WriteString(w, *reader)
	})
	server = httptest.NewServer(mux)
	t.Cleanup(server.Close)
	old := reimangaTicketURL
	reimangaTicketURL = server.URL + "/api/reader/ticket"
	t.Cleanup(func() { reimangaTicketURL = old })
	return server
}

func TestReiMangaPackPages(t *testing.T) {
	reader := reimangaReaderPage(
		`[{"page_number":2,"image_url":"","storage":"r2-pack"},{"page_number":1,"image_url":"","storage":"r2-pack"},{"page_number":3,"image_url":"","storage":"r2-pack"}]`,
		`{"gen":1,"bytes":40,"page_count":3,"index":{"g":1,"p":[[10,700,1022],[5,700,511],[20,700,1022]],"s":[3],"v":1},"urls":["https://cdn.example/999/2786703/1-x.rpk"]}`)
	server := reimangaServer(t, &reader)
	r := NewReiManga(&Grabber{URL: server.URL + "/manga/dr-stone-apc5f-999", Settings: &Settings{}})
	chapters, errs := r.FetchChapters()
	if len(errs) > 0 {
		t.Fatal(errs)
	}
	chapter, err := r.FetchChapter(chapters[0])
	if err != nil {
		t.Fatal(err)
	}
	if chapter.ID != "/manga/dr-stone-apc5f-999/2786703" || chapter.PagesCount != 3 {
		t.Errorf("chapter = %s, %d pages", chapter.ID, chapter.PagesCount)
	}
	wantRanges := []string{"bytes=0-9", "bytes=10-14", "bytes=15-34"}
	for i, p := range chapter.Pages {
		if p.Number != int64(i+1) || p.URL != "https://cdn.example/999/2786703/1-x.rpk" || p.Headers["Range"] != wantRanges[i] {
			t.Errorf("page %d = %d %s %v, want range %s", i, p.Number, p.URL, p.Headers, wantRanges[i])
		}
	}

	// the range as asked, the whole pack cut to it, anything else refused
	pack := []byte("0123456789abcdeFGHIJKLMNOPQRSTUVWXYZ!?#####")[:40]
	tr := chapter.Pages[1].Transform
	if b, err := tr(pack[10:15]); err != nil || string(b) != "abcde" {
		t.Errorf("Transform(range) = %q, %v", b, err)
	}
	if b, err := tr(pack); err != nil || string(b) != "abcde" {
		t.Errorf("Transform(whole pack) = %q, %v", b, err)
	}
	if _, err := tr(pack[:7]); err == nil {
		t.Error("Transform took a short answer")
	}
}

func TestReiMangaURLPages(t *testing.T) {
	pages, err := reimangaPages(reimangaReaderPage(
		`[{"page_number":1,"image_url":"https://img.example/sbox/1/1.webp","storage":"sbox"},{"page_number":2,"image_url":"https://img.example/sbox/1/2.webp","storage":"sbox"}]`, ""))
	if err != nil {
		t.Fatal(err)
	}
	if len(pages) != 2 || pages[0].URL != "https://img.example/sbox/1/1.webp" || pages[1].URL != "https://img.example/sbox/1/2.webp" ||
		pages[0].Headers != nil || pages[0].Transform != nil {
		t.Errorf("pages = %+v", pages)
	}
}

func TestReiMangaPagesRefused(t *testing.T) {
	for name, reader := range map[string]string{
		"no images":       reimangaReaderPage(`[]`, ""),
		"unknown storage": reimangaReaderPage(`[{"page_number":1,"image_url":"","storage":"googleDrive"}]`, ""),
		"no pack":         reimangaReaderPage(`[{"page_number":1,"image_url":"","storage":"r2-pack"}]`, ""),
		"pack version": reimangaReaderPage(`[{"page_number":1,"image_url":"","storage":"r2-pack"}]`,
			`{"bytes":10,"index":{"p":[[10,1,1]],"v":2},"urls":["https://cdn.example/x.rpk"]}`),
		"pack count": reimangaReaderPage(`[{"page_number":1,"image_url":"","storage":"r2-pack"}]`,
			`{"bytes":20,"index":{"p":[[10,1,1],[10,1,1]],"v":1},"urls":["https://cdn.example/x.rpk"]}`),
		"pack too short": reimangaReaderPage(`[{"page_number":1,"image_url":"","storage":"r2-pack"}]`,
			`{"bytes":5,"index":{"p":[[10,1,1]],"v":1},"urls":["https://cdn.example/x.rpk"]}`),
	} {
		if pages, err := reimangaPages(reader); err == nil {
			t.Errorf("%s: got %d pages, want an error", name, len(pages))
		}
	}
}
