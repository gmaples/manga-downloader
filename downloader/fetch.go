// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloader

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	stdhttp "net/http"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/elboletaire/manga-downloader/grabber"
	"github.com/elboletaire/manga-downloader/http"
	"github.com/elboletaire/manga-downloader/notice"
)

// retryDelay is the delay between retry attempts. rateLimitDelay is the wait
// after a 429 whose response didn't say how long to back off: a rate limit
// needs longer than a blip. Package-level vars so tests can shrink them.
var (
	retryDelay     = time.Second
	rateLimitDelay = 10 * time.Second
)

// File represents a downloaded file
type File struct {
	Data []byte
	Page uint
}

// ProgressCallback is a function type for progress updates with optional error
type ProgressCallback func(page, progress int, err error)

// FetchChapter downloads all the pages of a chapter, stopping at the first page
// that fails for good. Cancelling ctx cuts retry waits short; pages already
// launched still finish.
func FetchChapter(ctx context.Context, site grabber.Site, chapter *grabber.Chapter, onprogress ProgressCallback) ([]*File, error) {
	return FetchChapterLimited(ctx, site, chapter, nil, onprogress)
}

// beforeResult runs as FetchChapterLimited starts waiting for its pages;
// tests use it to have every page finish first
var beforeResult = func(done <-chan bool) {}

// FetchChapterLimited is FetchChapter with lim pacing every page request,
// in place of the site's own PagePacer once lim has a pace (Limiter). A page
// that gets a 429 waits as lim says and is fetched again, as often as lim
// allows, without using up its retries; the other pages are kept.
func FetchChapterLimited(ctx context.Context, site grabber.Site, chapter *grabber.Chapter, lim Limiter, onprogress ProgressCallback) ([]*File, error) {
	var pace func()
	if p, ok := site.(grabber.PagePacer); ok {
		pace = p.WaitPage
	}

	// The first page error cancels stop: no page launches after it and the
	// retry waits end, so a dead chapter isn't retried page by page. A cancelled
	// ctx only cuts the waits short.
	stop, cancelStop := context.WithCancel(context.WithoutCancel(ctx))
	defer cancelStop()
	wait, cancelWait := context.WithCancel(ctx)
	defer cancelWait()
	context.AfterFunc(stop, cancelWait)

	wg := sync.WaitGroup{}
	guard := make(chan struct{}, site.GetMaxConcurrency().Pages)
	errChan := make(chan error, 1)
	done := make(chan bool)
	// A local (not the named return) so page goroutines write into a slice that
	// can never be nilled out from under them. If a page fails and the function
	// returns early below, `return nil, err` sets the named return to nil - any
	// page goroutine still downloading would then write to a nil slice and panic
	// ("index out of range"). res is only handed to the caller on the success
	// path, so such late writes are just garbage the GC reclaims.
	res := make([]*File, len(chapter.Pages)) // Pre-allocate slice with correct size

	for i, page := range chapter.Pages {
		select {
		case guard <- struct{}{}:
		case <-stop.Done():
		}
		if stop.Err() != nil {
			break
		}
		wg.Add(1)
		go func(page grabber.Page, idx int) {
			defer wg.Done()

			referer := site.BaseUrl()
			if page.NoReferer {
				referer = ""
			}
			params := http.RequestParams{
				URL:     page.URL,
				Referer: referer,
				Headers: page.Headers,
				Accept:  http.ImageAccept,
			}
			file, err := fetchFile(stop, wait, params, uint(page.Number), site.GetRetries(), page.Transform, pace, lim)
			if err != nil && stop.Err() == nil {
				// the other servers site-mirrors.txt names for the page's host
				for _, u := range mirrorURLs(lim, page.URL) {
					notice.Info("page %d: %s failed (%s), trying %s", page.Number, hostOf(page.URL), err, hostOf(u))
					params.URL = u
					f, merr := fetchFile(stop, wait, params, uint(page.Number), site.GetRetries(), page.Transform, pace, lim)
					if merr == nil {
						notice.Info("page %d: got it from %s", page.Number, hostOf(u))
						file, err = f, nil
						break
					}
					notice.Info("page %d: %s failed too (%s)", page.Number, hostOf(u), merr)
				}
			}

			if err != nil {
				select {
				case errChan <- fmt.Errorf("page %d: %w", page.Number, err):
					onprogress(idx, idx, err)
				default:
				}
				cancelStop()
				<-guard
				return
			}

			res[idx] = file         // Store file directly in pre-allocated slice
			onprogress(1, idx, nil) // Progress by 1 page at a time
			<-guard
		}(page, i)
	}

	go func() {
		wg.Wait()
		close(done)
	}()

	beforeResult(done)
	var err error
	select {
	case err = <-errChan:
	case <-done:
		// An error sent just before done closed may still be in errChan; select would pick at random.
		select {
		case err = <-errChan:
		default:
		}
	}
	close(guard)
	if err != nil {
		return nil, err
	}

	// sort files by page number
	sort.SliceStable(res, func(i, j int) bool {
		return res[i].Page < res[j].Page
	})

	return res, nil
}

// FetchFile gets an online file, retrying a failure up to retries more times
// (see fetchFile); transform, if non-nil, post-processes the bytes, and
// cancelling ctx abandons a retry's wait.
func FetchFile(ctx context.Context, params http.RequestParams, page uint, retries uint8, transform func([]byte) ([]byte, error)) (*File, error) {
	return fetchFile(context.WithoutCancel(ctx), ctx, params, page, retries, transform, nil, nil)
}

// fetchFile is FetchFile with an optional pace, called before every attempt,
// and lim, which replaces pace once it has a pace of its own and handles
// 429s: they're retried as long as lim allows, not counting as attempts.
// stop refuses attempts once cancelled; wait ends the retry waits.
func fetchFile(stop, wait context.Context, params http.RequestParams, page uint, retries uint8, transform func([]byte) ([]byte, error), pace func(), lim Limiter) (file *File, err error) {
	orig := params.URL
	// attempt counts the tries: a 429 waited out isn't one
	for attempt := uint8(0); ; {
		if stop.Err() != nil {
			return nil, cancelled(stop, err)
		}
		var gen uint64
		if lim != nil {
			if gen, err = lim.Wait(wait); err != nil {
				return nil, err
			}
		}
		if pace != nil && (lim == nil || !lim.Listed()) {
			pace()
			if stop.Err() != nil {
				return nil, cancelled(stop, err)
			}
		}
		var data []byte
		data, err = fetchFileOnce(params)
		if lim != nil {
			lim.Done(int64(len(data)), Trouble(err))
		}
		if err == nil {
			err = checkPage(data)
		}
		if err == nil && transform != nil {
			data, err = transform(data)
		}
		if err == nil {
			err = checkPage(data)
		}
		if err == nil {
			file = &File{
				Data: data,
				Page: page,
			}
			return
		}
		if TooManyRetry(lim, gen, err) {
			notice.Info("page %d: %s answered 429 (too many requests), waiting to try again", page, hostOf(params.URL))
			// lim.Wait sits out the cooldown; a 429 isn't one of the retries
			continue
		}
		if tooMany(err) && lim != nil {
			// lim gave up on it
			return nil, err
		}
		if errors.Is(err, errChallengePage) || attempt >= retries {
			return nil, err
		}
		// A URL with a query may be signed, and an extra parameter would break it.
		if !strings.Contains(orig, "?") {
			params.URL = bustCache(orig)
		}

		delay := retryWait(err)
		notice.Info("page %d: %s, trying again in %s (try %d of %d)", page, err, delay.Round(time.Millisecond), attempt+2, retries+1)
		t := time.NewTimer(delay)
		select {
		case <-wait.Done():
			t.Stop()
			return nil, cancelled(wait, err)
		case <-t.C:
		}
		attempt++
	}
}

// cancelled is the error of an attempt that ctx stopped, with the failure it
// was about to retry when there is one.
func cancelled(ctx context.Context, last error) error {
	if last == nil {
		return ctx.Err()
	}
	return fmt.Errorf("%w (while waiting to retry after: %w)", ctx.Err(), last)
}

// bustCache appends a unique retry= query to a URL, so a CDN's cached 404
// is skipped. It's only called on URLs without a query.
func bustCache(rawURL string) string {
	return rawURL + "?retry=" + strconv.FormatInt(time.Now().UnixNano(), 36)
}

// retryWait is the delay before retrying after err. A 429 waits out its
// Retry-After (or rateLimitDelay): a retry sooner would hit the rate limit again.
func retryWait(err error) time.Duration {
	var se *http.StatusError
	if errors.As(err, &se) && se.Code == stdhttp.StatusTooManyRequests {
		if se.RetryAfter > 0 {
			return se.RetryAfter
		}
		return rateLimitDelay
	}
	return retryDelay
}

// fetchFileOnce performs a single GET + body read attempt. DisableRetry is
// set so the HTTP package's own retry loop doesn't fire — FetchFile has its
// own retry loop and the two would otherwise multiply for every 5xx page.
func fetchFileOnce(params http.RequestParams) (data []byte, err error) {
	params.DisableRetry = true
	body, err := http.Get(params)
	if err != nil {
		return
	}
	defer body.Close()

	data, err = io.ReadAll(body)
	return
}

// errHTMLPage is what a page answered with an HTML document (usually with a
// 200) gets.
var errHTMLPage = errors.New("not an image (got an HTML page)")

// errChallengePage is an HTML page from a bot check (Cloudflare, DDoS-Guard).
// Refetching it gives the same page, so it isn't retried.
var errChallengePage = fmt.Errorf("%w: a challenge page", errHTMLPage)

// checkPage returns errHTMLPage when data is an HTML document, or
// errChallengePage when that document is a bot check. Any other bytes pass,
// including formats imgfmt doesn't know, and SVG (XML).
func checkPage(data []byte) error {
	if !isHTMLPage(data) {
		return nil
	}
	if isChallengePage(data) {
		return errChallengePage
	}
	return errHTMLPage
}

// isChallengePage matches the markers of the bot checks seen in the wild.
func isChallengePage(data []byte) bool {
	lower := bytes.ToLower(data)
	for _, marker := range []string{
		"<title>just a moment",
		"/cdn-cgi/challenge-platform/",
		"cf_chl_",
		"attention required! | cloudflare",
		`id="challenge-form"`,
		"<title>ddos-guard",
		"/.well-known/ddos-guard/js-challenge",
	} {
		if bytes.Contains(lower, []byte(marker)) {
			return true
		}
	}
	return false
}

// isHTMLPage matches only HTML openers. http.DetectContentType isn't used:
// it calls an SVG that starts with a comment text/html.
func isHTMLPage(data []byte) bool {
	head := bytes.TrimLeft(data, "\t\r\n \ufeff")
	head = head[:min(len(head), 16)]
	lower := bytes.ToLower(head)
	for _, opener := range []string{"<!doctype html", "<html", "<head", "<body"} {
		if bytes.HasPrefix(lower, []byte(opener)) {
			return true
		}
	}
	return false
}
