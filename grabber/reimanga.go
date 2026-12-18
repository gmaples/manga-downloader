// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package grabber

import (
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/elboletaire/manga-downloader/http"
)

// ReiManga reads reimanga.net. The series page lists every chapter
// (a#chapter-{id} rows). A chapter page holds no images: it carries a
// readerNonce, which /api/reader/ticket trades for a one-time link to the
// reader on another host, and that reader page lists the pages, either as
// image URLs or as byte ranges of one pack file (storage "r2-pack"), each
// range a whole image.
type ReiManga struct {
	*Grabber
	doc  *goquery.Document
	page *url.URL
}

// ReiMangaChapter is a chapter, its ID being the reader path
// (/manga/{slug}-{manga id}/{chapter id})
type ReiMangaChapter struct {
	Chapter
	URL string
}

// NewReiManga returns the reimanga.net grabber
func NewReiManga(g *Grabber) *ReiManga {
	return &ReiManga{Grabber: g}
}

var _ Linker = (*ReiManga)(nil)

// reimangaSeriesPathRe is a series path, capturing the manga id; a reader
// path adds the chapter id
var (
	reimangaSeriesPathRe = regexp.MustCompile(`^/manga/[^/]+-(\d+)/?$`)
	reimangaReaderPathRe = regexp.MustCompile(`^(/manga/[^/]+-\d+)/(\d+)/?$`)
)

// reimangaSeriesMarkers and reimangaReaderMarkers are the platform's markup
// on a series page (its chapter rows and the manga record's rawkuma_url) and
// on a chapter page (the handoff to the reader)
var (
	reimangaSeriesMarkers = []string{`id="chapter-`, `rawkuma_url`}
	reimangaReaderMarkers = []string{`ChapterHandoffView`, `readerNonce`}
)

// reimangaNonceRe reads a chapter page's readerNonce, escaped or not
var reimangaNonceRe = regexp.MustCompile(`readerNonce\\?"\s*:\s*\\?"([^"\\]+)`)

// reimangaNumberRe reads a row's number, after the optional "Vol.N"
var reimangaNumberRe = regexp.MustCompile(`Chapter\s+([0-9]+(?:\.[0-9]+)?)`)

// reimangaVolumeRe reads a row's "Vol.N"
var reimangaVolumeRe = regexp.MustCompile(`^Vol\.\s*(\d+)$`)

// Test matches a series or chapter page of the platform by its markup
func (r *ReiManga) Test() (bool, error) {
	u, err := url.Parse(r.URL)
	if err != nil {
		return false, nil
	}
	switch {
	case reimangaSeriesPathRe.MatchString(u.Path):
		return pageHasMarkup(r.Grabber, r.URL, reimangaSeriesMarkers...), nil
	case reimangaReaderPathRe.MatchString(u.Path):
		return pageHasMarkup(r.Grabber, r.URL, reimangaReaderMarkers...), nil
	}
	return false, nil
}

// seriesURL returns the series page of the URL: a chapter link gives its
// series, so a pasted chapter link loads the whole series
func (r *ReiManga) seriesURL() (string, error) {
	u, err := url.Parse(r.URL)
	if err != nil {
		return "", err
	}
	path := u.Path
	if m := reimangaReaderPathRe.FindStringSubmatch(path); m != nil {
		path = m[1]
	}
	if !reimangaSeriesPathRe.MatchString(path) {
		return "", errSeriesNotFound(r.URL)
	}
	return u.Scheme + "://" + u.Host + strings.TrimSuffix(path, "/"), nil
}

// fetchSeries fetches the series page once
func (r *ReiManga) fetchSeries() (*goquery.Document, error) {
	if r.doc != nil {
		return r.doc, nil
	}
	series, err := r.seriesURL()
	if err != nil {
		return nil, err
	}
	body, final, err := http.GetFinal(http.RequestParams{URL: series})
	if err != nil {
		return nil, err
	}
	defer body.Close()
	doc, err := goquery.NewDocumentFromReader(body)
	if err != nil {
		return nil, err
	}
	page, err := url.Parse(final)
	if err != nil {
		return nil, err
	}
	r.doc = doc
	r.page = page
	return doc, nil
}

// FetchTitle returns the series title, from its JSON-LD, else its h1
func (r *ReiManga) FetchTitle() (string, error) {
	doc, err := r.fetchSeries()
	if err != nil {
		return "", err
	}
	title := ""
	doc.Find(`script[type="application/ld+json"]`).EachWithBreak(func(_ int, s *goquery.Selection) bool {
		var ld struct {
			Type string `json:"@type"`
			Name string `json:"name"`
		}
		if json.Unmarshal([]byte(s.Text()), &ld) == nil && ld.Type == "ComicSeries" {
			title = sanitizeTitle(ld.Name)
		}
		return title == ""
	})
	if title == "" {
		title = sanitizeTitle(doc.Find("h1").First().Text())
	}
	if title == "" {
		return "", fmt.Errorf("no title found in %s", r.URL)
	}
	return title, nil
}

// FetchChapters returns the chapters of the series page's rows
func (r *ReiManga) FetchChapters() (Filterables, []error) {
	doc, err := r.fetchSeries()
	if err != nil {
		return nil, []error{err}
	}
	lang := pageLanguage(doc)
	rows := doc.Find(`a[id^="chapter-"]`)
	if rows.Length() == 0 {
		return nil, []error{fmt.Errorf("no chapter rows in %s", r.URL)}
	}

	var chapters Filterables
	var errs []error
	rows.Each(func(_ int, row *goquery.Selection) {
		href, ok := row.Attr("href")
		if !ok {
			return
		}
		ref, err := url.Parse(href)
		if err != nil || !reimangaReaderPathRe.MatchString(ref.Path) {
			errs = append(errs, fmt.Errorf("chapter %s: not a chapter link", href))
			return
		}
		number, volume, title, ok := reimangaRow(row)
		if !ok {
			errs = append(errs, fmt.Errorf("chapter %s: no number", href))
			return
		}
		chapters = append(chapters, &ReiMangaChapter{
			Chapter: Chapter{
				Number:   number,
				Title:    title,
				Volume:   volume,
				Language: lang,
				ID:       ref.Path,
				Label:    Label{Style: LabelNumbered, Number: strconv.FormatFloat(number, 'f', -1, 64)},
			},
			URL: r.page.ResolveReference(ref).String(),
		})
	})
	return chapters, errs
}

// reimangaRow reads a row: "Vol.1" (optional), "Chapter 1", then
// "- Chapter 1 : Stone World" in the grey title span
func reimangaRow(row *goquery.Selection) (number float64, volume int, title string, ok bool) {
	head := row.Find("span.text-sm").First()
	if head.Length() == 0 {
		return 0, 0, "", false
	}
	vol := head.Find("span.text-blue-400").First()
	if m := reimangaVolumeRe.FindStringSubmatch(strings.TrimSpace(vol.Text())); m != nil {
		volume, _ = strconv.Atoi(m[1])
	}
	grey := head.Find("span.text-gray-400").First()
	title = sanitizeTitle(strings.TrimPrefix(strings.TrimSpace(grey.Text()), "-"))

	own := head.Clone()
	own.Find("span").Remove()
	m := reimangaNumberRe.FindStringSubmatch(own.Text())
	if m == nil {
		return 0, 0, "", false
	}
	number, err := strconv.ParseFloat(m[1], 64)
	if err != nil {
		return 0, 0, "", false
	}
	return number, volume, title, true
}

// LinkedID returns the chapter a chapter link names, "" for a series link
func (r *ReiManga) LinkedID() string {
	series, err := r.seriesURL()
	if err != nil {
		return ""
	}
	return r.pathLinkedID(series)
}

// reimangaImage is a page of the reader's chapter record
type reimangaImage struct {
	PageNumber int    `json:"page_number"`
	ImageURL   string `json:"image_url"`
	Storage    string `json:"storage"`
}

// reimangaPack is the reader's pack: one file holding every page, index.p
// listing each page's [bytes, width, height] in order
type reimangaPack struct {
	Bytes     int64 `json:"bytes"`
	PageCount int   `json:"page_count"`
	Index     struct {
		P [][]int64 `json:"p"`
		V int       `json:"v"`
	} `json:"index"`
	URLs []string `json:"urls"`
}

// reimangaJSONAfter decodes the JSON value after the first key in page (the
// reader's RSC payload, with its quotes unescaped)
func reimangaJSONAfter(page, key string, v any) bool {
	i := strings.Index(page, key)
	if i < 0 {
		return false
	}
	return json.NewDecoder(strings.NewReader(page[i+len(key):])).Decode(v) == nil
}

// reimangaPages reads the pages of a reader page: an image URL as it is, a
// pack page as its byte range of the pack file
func reimangaPages(reader string) ([]Page, error) {
	page := strings.ReplaceAll(reader, `\"`, `"`)
	var images []reimangaImage
	if !reimangaJSONAfter(page, `"images":`, &images) || len(images) == 0 {
		return nil, fmt.Errorf("no pages in the reader")
	}
	sort.SliceStable(images, func(i, j int) bool { return images[i].PageNumber < images[j].PageNumber })

	var pack *reimangaPack
	var offsets []int64
	pages := make([]Page, 0, len(images))
	for i, img := range images {
		n := int64(i + 1)
		if img.ImageURL != "" {
			pages = append(pages, Page{Number: n, URL: img.ImageURL})
			continue
		}
		if img.Storage != "r2-pack" {
			return nil, fmt.Errorf("page %d: no image URL, storage %q", n, img.Storage)
		}
		if pack == nil {
			pack = &reimangaPack{}
			if !reimangaJSONAfter(page, `"pack":`, pack) {
				return nil, fmt.Errorf("page %d: no pack in the reader", n)
			}
			if pack.Index.V != 1 || len(pack.URLs) == 0 || len(pack.Index.P) != len(images) {
				return nil, fmt.Errorf("unknown pack (version %d, %d pages for %d images, %d urls)",
					pack.Index.V, len(pack.Index.P), len(images), len(pack.URLs))
			}
			var off int64
			for _, p := range pack.Index.P {
				if len(p) == 0 || p[0] <= 0 {
					return nil, fmt.Errorf("unknown pack index entry %v", p)
				}
				offsets = append(offsets, off)
				off += p[0]
			}
			if off > pack.Bytes {
				return nil, fmt.Errorf("pack index covers %d bytes of %d", off, pack.Bytes)
			}
		}
		start, size := offsets[i], pack.Index.P[i][0]
		pages = append(pages, Page{
			Number:    n,
			URL:       pack.URLs[0],
			Headers:   map[string]string{"Range": fmt.Sprintf("bytes=%d-%d", start, start+size-1)},
			Transform: reimangaRange(start, size, pack.Bytes),
		})
	}
	return pages, nil
}

// reimangaRange checks a pack page's bytes: the range asked for, or the
// whole pack when the server ignored the Range, which it's cut from
func reimangaRange(start, size, total int64) func([]byte) ([]byte, error) {
	return func(b []byte) ([]byte, error) {
		switch int64(len(b)) {
		case size:
			return b, nil
		case total:
			return b[start : start+size], nil
		}
		return nil, fmt.Errorf("got %d bytes, want %d", len(b), size)
	}
}

// reimangaTicketURL is the api that trades a chapter's nonce for its reader
// link. A var so tests can point it at a server.
var reimangaTicketURL = "https://reimanga.net/api/reader/ticket"

// FetchChapter reads a chapter's nonce, trades it for the reader link and
// reads the pages there
func (r *ReiManga) FetchChapter(f Filterable) (*Chapter, error) {
	rc := f.(*ReiMangaChapter)
	m := reimangaReaderPathRe.FindStringSubmatch(rc.ID)
	if m == nil {
		return nil, fmt.Errorf("chapter %s: not a chapter path", rc.ID)
	}
	chapterID, _ := strconv.ParseInt(m[2], 10, 64)
	mangaID, _ := strconv.ParseInt(reimangaSeriesPathRe.FindStringSubmatch(m[1])[1], 10, 64)

	chapterPage, err := http.GetText(http.RequestParams{URL: rc.URL})
	if err != nil {
		return nil, err
	}
	nm := reimangaNonceRe.FindStringSubmatch(chapterPage)
	if nm == nil {
		return nil, fmt.Errorf("chapter %s: no reader nonce on its page", rc.ID)
	}
	req, _ := json.Marshal(map[string]any{"chapterId": chapterID, "mangaId": mangaID, "nonce": nm[1], "src": "reader"})
	answer, err := http.PostText(http.RequestParams{
		URL:     reimangaTicketURL,
		Referer: rc.URL,
		Origin:  r.page.Scheme + "://" + r.page.Host,
		Body:    string(req),
		Headers: map[string]string{"Content-Type": "application/json"},
		Accept:  "application/json",
	})
	if err != nil {
		return nil, fmt.Errorf("chapter %s: reader ticket: %w", rc.ID, err)
	}
	var ticket struct {
		URL string `json:"url"`
	}
	if json.Unmarshal([]byte(answer), &ticket) != nil || ticket.URL == "" {
		return nil, fmt.Errorf("chapter %s: the site gave no reader link", rc.ID)
	}
	reader, err := http.GetText(http.RequestParams{URL: ticket.URL, Referer: r.BaseUrl()})
	if err != nil {
		return nil, fmt.Errorf("chapter %s: reader: %w", rc.ID, err)
	}
	pages, err := reimangaPages(reader)
	if err != nil {
		return nil, fmt.Errorf("chapter %s: %w", rc.ID, err)
	}

	return &Chapter{
		Title:      rc.GetTitle(),
		Number:     rc.GetNumber(),
		Volume:     rc.Volume,
		Language:   rc.Language,
		ID:         rc.ID,
		Label:      rc.Label,
		PagesCount: int64(len(pages)),
		Pages:      pages,
	}, nil
}
