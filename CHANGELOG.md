# Changelog

This fork's builds, newest first. Each version is a git tag on the commit the
build was made from. Builds are numbered `vX.Y.Z-series-folders.N`: the
upstream release merged in (v25.2.0 up to build 27, v25.3.0 for builds 28 to 46,
v26.0.0 from build 47),
this fork's name, and the build number, which keeps counting across upstream
releases. In Windows, an exe's Properties > Details show the same version as
`X.Y.Z.N`; on Android
the build number is the app's version code. Add an entry here with each
new build.

This file, the README's "About this fork" section, `BUILD_GUIDELINES.md`,
`handoff/`, `.github/workflows/fork-macos.yaml` (a manual macOS build, run
from the Actions tab) and `.github/workflows/fork-windows.yaml` (Windows tests
and repeated timing tests) belong to this fork only. Keep fork notes out of upstream's
files (AGENTS.md, the workflows), so the feature commits can be offered to
[elboletaire/manga-downloader](https://github.com/elboletaire/manga-downloader)
as they are.

What the fork changes, and why, is described in the README's
"About this fork" section. Android details are in [docs/android.md](docs/android.md).

## v26.0.0-series-folders.56 (2026-11-30): Library mode, the #502 gaps

Branch `library-suggestions`, on `fork-library-3-app` (PR #52). The
suggestions for the gaps against elboletaire's #502, from the Library mode
review, that Greg said yes to.

- **Keys are the download flags:** `series.yaml` takes every download flag
  but `--delete-series`, `--force` and `--version`, and reads each value with
  the flag's own parser. The flags are registered in one place
  (`downloadflags`), so a new flag is a key with no other code.
- **Fork-only parts apart:** the folder-language guess is one call in
  `core/library_fork.go`, and the fork's own flags (`--age`,
  `--folder-language`, `--dedupe`) are in `downloadflags/flags_fork.go`, so
  the upstream cut leaves them out without edits.
- **A check that needs a person fails at once in the CLI:** `library` doesn't
  open a browser window for a check a headless browser can't pass, or wait
  on a puzzle. That series fails, naming the site, and the list goes on. The
  app's Library tab still opens the window, since the app runs other
  downloads at the same time.
- **Progress bars:** the library command shows the download's bars on a
  terminal, and plain lines in a pipe or a log.
- **Docs:** a Library line in the README's features, a Docker example, and the
  note that the image's `-o /downloads` wins over `defaults: output-dir`.

Checked: upstream's `make test`, `make test/demo`, `make test/gui` and
`make check/website` pass; the browser tests for the new switch run against
a real Chromium; the CLI on a pseudo-terminal and the app's Library tab (the
browser-bridge build) on the demo sites. Not run on a Windows PC yet.

## v26.0.0-series-folders.55 (2026-11-30): Library mode review fixes

Branch `fork-library-3-app` (PR #52), after PR #45 was merged into master and
up the library branches. Greg's answers to the Library mode review.

- **Second language, own folder:** the folder language guess takes the
  series' own language first, so the same title in another language gets
  its own `Title [xx]` folder instead of the first one's. An untagged folder
  is kept only when it already holds this series' files. The line is
  written into the entry being updated, so one url listed in two languages
  gets a value in each entry.
- **A bad entry fails alone:** a typo or a value of the wrong kind fails
  that entry, with its line; the others update. The app shows the problem
  in the window's language, and the edit form can empty a typo's key.
- **Restart and resume:** a library update's Restart in Activity, and a
  library series from the last session (history.txt's `library: yes`), go
  through the library with the entry's settings and folder; the next start
  doesn't ready a library series for Download.
- **Pacing files:** library updates read `site-rate-limits.txt`,
  `site-parallel.txt` and `site-mirrors.txt` from the app's output folder,
  like one-off downloads.
- **Edit form:** Save writes only the keys changed, so a value written while
  the form was open stays.
- **Ukrainian:** папка, заблокований, параметри, counters number-first;
  `docs/uk/app.md` has a Library section; the glossary has its terms.
- **Translated errors:** the common file and settings mistakes
  (`errors.library.*`, in all five languages).
- **All-locked series:** no guess and no write until a chapter can be read.
- **Quoting and edges:** a value with an apostrophe is written in single
  quotes with the apostrophe doubled; a backslash error in double quotes
  explains how to write a Windows path; `skip-existing: false`, the same url
  and language twice, and a second YAML document are refused; an empty
  `folder-language:` is filled in place; the CLI applies `browser-visible`.
- **Dependency:** `go.yaml.in/yaml/v3` replaces `gopkg.in/yaml.v3`.

## v26.0.0-series-folders.54 (2026-11-29): the Library tab

Branch `fork-library-3-app`, on build 53's branch. Step 4 of the Library mode
build plan (elboletaire's #502).

- A Library tab beside Options and Activity lists `series.yaml`: each series'
  title, folder, options and how its last update went. *Add this series*
  adds the loaded series with its language and group; *Edit* and *Remove*
  change only that entry's lines, keeping the file's comments.
- *Update all* and *Update* download what's missing of each series, one after
  another, each as a download of its own in Activity, with the folder
  language guessed and written once as the command does. *Stop* and Cancel
  all stop the queue.
- With no `output-dir` in `defaults`, the app saves into *Manga Downloader*
  inside its output folder (the command uses `-o`).
- The tab reads the file again when it shows, when the window gets the focus
  back and when an update changes, so hand edits are never written over.
- Strings in all five window languages; the app guide has a Library section.

Checked live in the real app (`wails dev` under Xvfb, driven by Playwright)
with mangadex: a series added from the window, *Update all* saved it into
`Title [en]` and wrote `folder-language: en`; a series added to the file by
hand showed at the next focus, *Update* saved its 4 chapters into
`Title [es-LA]` and kept the hand comment; *Edit* wrote `format: epub` in
place; a second *Update all* left the file as it was; *Remove* took the entry
out. Not yet run on the Windows PC.

## v26.0.0-series-folders.53 (2026-11-29): the library command

Branch `fork-library-2-yaml`, commit `735c4c5`, on build 52's branch. Steps 2
and 3 of the Library mode build plan (elboletaire's #502).

- `manga-downloader library [file]` updates every series in `series.yaml`
  (next to `gui.json` by default). Each series gets every chapter it doesn't
  have, into its own folder. A series that fails is reported and the next one
  goes on, and a summary ends the run. `--list` prints each entry's settings
  and where each came from.
- An entry with no `folder-language` gets one at its first update, once: from
  the series' folder already there, else guessed, else `none`. It's written
  into the entry, the only change made to the file. A written value is never
  changed.
- `--folder-language <tag>` (or `none`) names a series folder's tag on a
  one-off download. One-offs never guess.
- New dependency: `gopkg.in/yaml.v3`.

Checked live on the command line with a 4-series mangadex library: 6 files
saved and verified, an unsupported site reported, `folder-language` written
once per entry with the comments kept. A second run saved nothing and left
the file as it was. Not yet run on the Windows PC; the app has no Library tab
yet (step 4).

## v26.0.0-series-folders.52 (2026-11-29): his series folders and history

Branch `fork-library-1-adopt`, commit `2c09be2`, on master `4bda0dd` (not on
the fork-split PRs #45 to #49). Step 1 of the Library mode build plan.

- *Series folders* is now elboletaire's `--series-folder` (issue #531, item
  3), on the command line too. The fork's *Guess language* switch is gone:
  one-off downloads never guess a language. A series already in exactly one
  `Title [xx]` folder from an earlier build keeps using it. A saved
  `seriesFolders` setting carries over.
- The URL box's drop-down is his: `history.json`, with each series' date
  (item 5). `history.txt` keeps the clock button's list, the last session and
  the [Adult Title] mask, which the drop-down still shows; the clock button's
  Clear empties both.
- `--delete-series` with `--series-folder` takes the series' folder.

Checked live on the command line (mangadex): a download into `One Piece/`, a
rerun reusing `One Piece [ca]/` with nothing fetched, and `--delete-series`
from it. Not yet run on the Windows PC.

## v26.0.0-series-folders.47 (2026-11-29): final, except macOS

Master `25194de`: upstream's master as of 2026-11-29 (`aa9a55d`, v26.0.0
and 20 commits since v25.3.0) merged into the fork by PR #43, with every
fork feature kept. This is the final build for Windows (app and command
line); no macOS build was made.

- **From upstream**: PDF output (CLI `--format pdf`, and PDF in the app's
  format list), mangafire volume links that land on the linked volume,
  japscan.foo with its puzzle solved in the browser window, anime-sama.to,
  mangamoins.com, mangadot.net, toonkotsu.com, lunatoons.net, aquamanga.io
  and the grabber repairs from upstream's recent smoke runs.
- **Merge notes**: PDF names follow the fork's portable file-name rules; the
  duplicate check looks for `.pdf` files in a PDF run; a puzzle brings the
  fork's off-screen browser window on screen at once; the app's Ukrainian
  has the new PDF and linked-volume strings.
- The version now starts with 26.0.0, so the update check no longer offers
  26.0.0 as newer.
- Tested by the Go tests, the demo tests, the app's race tests, the 604
  frontend tests and the website build. Not yet run on Windows. Upstream's
  new macOS signing check can't run in the fork (no Apple signing keys).

## v25.3.0-series-folders.42 (2026-11-23)

Build 41 with the points from its Ukrainian re-review.

- **App, Ukrainian**: file sizes show the Ukrainian way, with a decimal comma
  and Ukrainian units («6,4 ГБ», «912,4 КБ», «5 Б»), in the Delete series
  dialog, the duplicate cleanup note and the log. English and the other
  languages are unchanged, and `log.txt` stays English.
- **App, Ukrainian**: three of the app's own messages reworded: the generic
  reader's and MangaPlus's chapter counts, the retry on another server, and
  the settled download level.

## v25.3.0-series-folders.41 (2026-11-23)

Build 40 with the fixes from its independent Ukrainian review.

- **App, log**: the messages the app writes itself (starting the browser,
  Cloudflare checks and what to do about them, page retries and other
  servers, rate limits and download levels, MangaPlus versions, the saved
  options) now show in Ukrainian. Reasons that come from sites stay as they
  are, and `log.txt` stays English. Spanish, Catalan and Japanese still show
  these in English.
- **Fit**: *Download N missing* is «Завантажити ще N» and the merged-parts
  button «Завантажити N розділів цілими», and the toolbar above the chapter
  list wraps instead of cutting off a button.
- **Wording**: nine small fixes, «розділ» only for chapters, a shorter
  per-site status.

## v25.3.0-series-folders.40 (2026-11-22)

Build 38 plus a Ukrainian interface. (Build 39 is reserved for the
senkuro.com grabber.)

- **App**: *Settings → Language* offers Українська, and a Ukrainian system
  picks it by itself. Every label, button, tooltip, dialog, status, log and
  error message the window words itself is translated, the newer features
  included (series folders, download groups, history, chapter marks,
  Download N missing, Delete series, duplicate cleanup, the VPN? tag), with
  Ukrainian's four plural forms.
- **Guide**: [docs/uk/app.md](docs/uk/app.md), the app guide in Ukrainian,
  and [docs/uk/glossary.md](docs/uk/glossary.md), the terms and rules the
  translation follows.
- **Still English** by design: chapter and file names, reasons that come
  from sites and the downloader, file sizes, `log.txt`, and the command
  line.

## v25.3.0-series-folders.39 (2026-11-23)

Master (build 36) plus **senkuro.com**. Builds 37, 38 and 40 to 42 are not in
it (their PRs merged to master after this build was made).

- **senkuro.com has its own grabber.** The site's chapter page shows the newest
  100 chapters only, so the generic reader stopped there: SPY×FAMILY loaded
  chapters 59-142 and missed the rest. The grabber reads the site's own data
  service (api.senkuro.com/graphql) and pages through every chapter, 100 at a
  time.
- The series folder gets the clean Russian title ("Семья шпиона"), not the
  page's "Манга Семья шпиона". A series downloaded before through the generic
  reader therefore gets a new folder.
- The site's age rating feeds the age check (0+, 12+, 16+, 18+).
- Chapter 64.5 of SPY×FAMILY is a one-page special illustration
  (3262×2560); the site serves it normally.
## v25.3.0-series-folders.38 (2026-11-21)

Build 37 plus *Delete series*, for a series downloaded twice under two
folder names.

- **App**: *Delete series*, last on the count's second line, asks first with
  the folder, file count and size, then moves the loaded series' files to the
  Recycle Bin 100 at a time, counting in the dialog and the log, and logs
  "Deleted series *name* from *folder*". With *Series folders* on, the folder
  goes whole; otherwise only the series' chapter files. The series leaves the
  history; its Activity rows stay but no longer mark the list. Refused while
  the series downloads or another copy writes into the folder.
- **Command line**: `--delete-series` moves the series' chapter files into
  `[Empty Me]/<series>` in the output directory; `--force` sends them to the
  Recycle Bin instead, and only runs elevated (administrator or root).

## v25.3.0-series-folders.37 (2026-11-21)

- **Missing and failed counts under the selection**: the "N of M selected"
  box above the chapter list is two lines; the second reads "N missing ·
  N failed". Missing is a chapter with no file and no mark; failed includes
  cancelled. Clicking either count selects exactly those chapters,
  highlights them in the list and scrolls to the first.

## v25.3.0-series-folders.36 (2026-11-21)

Master after PR #18 (build 34, duplicate cleanup) and PR #19 (build 35, live
activity and the history Load button), merged by merge commits. No other
changes from build 35.

## v25.3.0-series-folders.35 (2026-11-21)

Build 34 with live updates on everything a download does. In build 34 the
first app run on the Gintama folder spent 3 minutes 7 seconds moving 433
duplicates to the Recycle Bin, one call per file, and showed nothing until it
was done, so it looked as if nothing was downloading.

- **Duplicates go to the Recycle Bin in batches of 100**, one Windows call per
  batch instead of one per file.
- **The folder tidy-up shows as it goes**: the Activity header says which step
  it's on (looking at N files, comparing X of Y, moving X of Y to the Recycle
  Bin), and the log names each file moved as its batch is done. The command
  line prints the same.
- **More of the download in the log**: each chapter as it starts downloading
  (with its page count), each page that needed another server, and each page
  retried, with the wait and the try number. The command line's plain output
  prints each file saved.
- **History**: each series in the past-series list has a *Load* button that
  puts it in the URL box and loads it.

## v25.3.0-series-folders.34 (2026-11-21)

No more downloads of chapters that are already in the folder under another
name, and an Activity tab that shows only what is happening. On 2026-11-21 the
Gintama folder held every chapter from 1 to 704 except 34, but 674 of them
were named as mangalib titled them on 2026-11-14 (`Гинтама 141 - Chapter 141 …
[Sherlyn].cbz`), so *Skip existing files* looked for today's names, found
nothing, and counted 505 chapters missing.

- **Duplicates go to the Recycle Bin when a download starts** (with *Skip
  existing files* / `--skip-existing`, chapters packed one file each): two
  files with the same bytes, or two files of one chapter number whatever their
  title or group, are one chapter; the older is kept and the others are moved
  to the Recycle Bin (the Trash on macOS and Linux). Names that give two
  different chapter numbers are never merged, even with the same bytes.
- **A chapter number in the folder isn't downloaded again**, whatever its
  file is called, and of several releases of one missing number only the
  first listed is downloaded.
- **Chapter list**: a chapter is marked done when any file of its number is
  in the folder; hovering over the tick names the file, and over a failed
  mark says why.
- **Activity tab**: a row only for each chapter being fetched, downloaded or
  packed now. Each download's header counts the rest (downloading, queued,
  saved, already in the folder, failed) and the duplicates moved when it
  started. The log names each file moved and the file it duplicates.
- **Command line**: the same, printing each file moved and a total.

## v25.3.0-series-folders.33 (2026-11-21)

Master after PRs #13, #14 and #15 (builds 29 to 31) and PR #16 (build 32), plus correct exit codes
on the command line: it exits 1 when any chapter, volume or bundle failed
(fetch, file name, download or packing), not 0 as before; 0 only when
everything was saved or already existed. A bundle written without its failed
chapters exits 1 too. Ctrl+C still exits 130.

## v25.3.0-series-folders.32 (2026-11-21)

Commits `714f133`, `bbaa178` and `fafba1c`, with build 31 (`site-mirrors`)
merged in. Copies of the program running at once (two app windows, or the
app and the command line) on one download folder share the work instead of
stepping on each other. On 2026-11-21 two app windows saved 106 Gintama
chapters twice, as " v2" copies.

- **Chapters**: a chapter being downloaded is claimed with
  `<file>.downloading` next to its file. Another copy waits for it, then skips
  it once it's saved (with *Skip existing files*) or downloads it if the first
  copy failed. A claim untouched for 2 minutes (a copy closed mid-chapter) is
  ignored. Volumes and single-file downloads aren't covered.
- **Pace**: `site-pace.txt` next to `site-rate-limits.txt` holds each site's
  next request time, pause after a 429 and time between requests, shared by
  the copies under `site-pace.lock`. Each copy still learns its own parallel
  level.
- **History** (app): a save of `history.txt` reads the file first and keeps
  the series the other copy wrote.

## v25.3.0-series-folders.31 (2026-11-21)

Includes builds 29 and 30 (merged in). A page that fails on one server can be fetched from
others named in `site-mirrors.txt`, a new plain-text file next to
`site-rate-limits.txt`: one `host: other host, other host` line per server,
tried in order with the same path once the page's retries are used up.
Nothing is built in and the file is only read. App and command line alike.
Made for mangalib, whose main image server answers 400 for some old pages
(Gintama vol. 17 ch. 141-144) that its second server has.

## v25.3.0-series-folders.30 (2026-11-21)

Commit `3753bd8`, with build 29 (`54d9b02`) merged in. Two fixes for slow
downloads that were measured on Greg's PC.

- **A site's saved time comes back down.** `site-rate-limits.txt` held
  `mangalib.org: 2.25s` from a few 429s a week earlier, so every MangaLib
  page waited 2.25s whatever the learned level (about 1,600 pages an hour,
  where single page loads took about 1s). Now, after 5m of downloads from a
  site with no 429, its time is divided by 1.5 and saved, again after each
  further 5m, and once it would drop below 1s the line is taken out.
- **The app's log is saved.** Every log line also goes to `log.txt` next to
  `gui.json`, with its date and time; past 5 MB at a start it becomes
  `log-old.txt`. The command line already prints its log to the terminal.

## v25.3.0-series-folders.29 (2026-11-21)

A small **VPN?** tag in the desktop app next to a site that might need a VPN:
on its download bar, by the loaded series and under a failed load, with a
tooltip saying why. It shows only for a 451, a 403 page naming a country or
region block, or a site name that didn't resolve or resolved to 127.0.0.1 or
0.0.0.0. Ordinary 4xx and 5xx answers, 429s and timeouts never show it, and it
clears once the site works again. No VPN or proxy features; app only.

## v25.3.0-series-folders.28 (2026-11-21)

Commit `5f403ec`. Upstream's v25.3.0 (`b7c87ef`, six commits since v25.2.0)
merged into the fork, with every fork feature kept. The version now starts
with 25.3.0, so the update check no longer offers 25.3.0 as newer.

- **From upstream**: chikari.moe, manhuaplus.top and manhuaplus.org; the
  grabbers repaired after upstream's 2026-11-16 smoke run; chapter volumes
  read from more sites for *Volumes* auto; a *Clear* button in the log; the
  output folder is created when it's missing (the command line too), and a
  folder that can't be made fails the run before anything is downloaded.
- **Merge notes**: upstream's output-folder failure is reported per download
  group, like the fork's other run failures. The log drawer keeps its resize
  edge and gains *Clear*. Core now makes the series folder too, so a fork
  test that expected it not to was changed to expect the chapter saved.

## v25.2.0-series-folders.27 (2026-11-21)

Commit `e51cd22`. Fewer browser windows, in the desktop app and command line.

- **joilmang.com** loads in a hidden browser, with no window. A headless
  browser now passes its Vercel check by itself.
- **Hidden windows**: a site that needs a window opens it off the screen. It
  comes on screen, with the alert, only when the page hasn't loaded after 10
  seconds (a check waiting for you). A window you asked for (*Show the
  browser window*, `--browser-visible`) shows as before.
- **Saved browser profile**: the browser keeps its profile between runs, in
  the cache folder under `manga-downloader/browser`, so a check passed once
  is skipped until it expires (joilmang: about an hour). Up to 4 programs
  running at once each get their own.
- The Chrome flag `--disable-blink-features=AutomationControlled` stays:
  without it joilmang failed its check in every test.
- Tested on a Windows PC with a test build of the same changes: joilmang
  chapter 1 (16 JPEG pages) passed headless with an empty profile, in an
  off-screen window, and, with a kept profile, three later headless runs over
  20 minutes skipped the check. Build 27 itself has not been run there yet.

## v25.2.0-series-folders.26 (2026-11-21)

Commit `0dff8c8`, on top of builds 24 (download missing, restart) and 25
(the generic reader), merged together.

- **History in the URL box**: the arrow at the box's right end, or ↓ in the
  box, drops down the past series (the clock button's list). Typing narrows
  it by title or address, ↑/↓ move, Enter or a click puts the series in the
  box and loads it, Esc closes it. Adult titles stay *[Adult Title]* with
  their address shown; Clear is at the bottom. Typing or pasting a new link
  works as before.
- Tested by `make test`, `make test/demo`, `make test/gui` and in the browser
  mock; not yet run as the Windows app.

## v25.2.0-series-folders.25 (2026-11-21)

Commits `33cf3a6` and `445c4a6`, on top of build 24.

- **Chapter links told apart only by ids** (`/read/{uuid}/{uuid}`, as on
  honey-manga.com.ua) now form a list, numbered by their link text
  ("Том 1 - Розділ 2").
- **Readers drawn in an inner pane** are scrolled too, so their pages load.
- **Chapter titles stop at a date or time**, so "27 груд 2023 р., 22:46|211"
  or "2025-03-02" no longer end up in file names.
- Live on a Windows PC with the command line (a test build of `33cf3a6`):
  **senkuro.com** chapter 1 again 58 real JPEGs. **honey-manga.com.ua**: the
  generic reader found both chapters and every page address, in a headless
  browser, but the site's own image server (hmvolumestorage.b-cdn.net)
  resolves to 127.0.0.1 in public DNS, so no page could be fetched. That's
  the site, not the reader. The date fix was checked by tests only.

## v25.2.0-series-folders.24 (2026-11-21)

Commit `90a8cf0`, on top of build 22 (build 23 is a separate branch). One click downloads
whatever of a series is missing, and the Activity tab can restart chapters.

- **Download N missing**: a button above the chapter list, shown once
  anything of the series was saved or tried. It selects every chapter that
  isn't saved yet (no file in the folder, failed or cancelled) and starts
  them at once. Chapters already saved and those downloading now are left
  alone; while the series downloads, the missing ones join its queue. It
  replaces build 21's *Pick N unfinished*.
- **Restart N unfinished** on each download's header in the Activity tab:
  its failed and cancelled chapters (including the ones a cancel never
  started), or a last-session download's chapters to do. A failed or to-do
  row has its own restart button. A download of another series loads that
  series first, then starts.
- In a running download, a restarted failed chapter goes back in its queue,
  and its old failed row and failure are dropped from the summary.
- A restart downloads the whole chapter again: nothing of a failed try is
  kept.

## v25.2.0-series-folders.24 (2026-11-21)

Commit `7f49ed1`, on top of build 23. The generic reader learns two common
layouts that build 23 missed on its first live run.

- **A chapter list on its own page**: a series page that links to its list
  (".../chapters", or a tab named Chapters, Главы, Розділи, Capítulos...)
  is followed there.
- **A chapter list behind a tab**: in the hidden browser, a tab or button
  named like that is clicked before the page is read.
- **Page addresses inside a script's data** are found even when written
  escaped (`https:\u002F\u002F...`).
- Live on a Windows PC with the command line: **senkuro.com** (no built-in
  support) chapter 1 downloaded through the generic reader, 58 real JPEG
  pages, the same 58 the site's page lists; the hidden browser ran headless,
  no window. **honey-manga.com.ua** still fails: its chapter rows are buttons,
  not links. mangabuff.ru (geoblocked on that connection) and desu.me (no
  DNS there) couldn't be tried.

## v25.2.0-series-folders.23 (2026-11-21)

Commits `6696128` and `5cf65fd`, on top of build 22. A site with no built-in
support is tried anyway, by a generic reader, instead of stopping at "site not
recognised".

- **Plain page first**: the chapter list is guessed from the page's links (the
  largest set that differ only in a number, under the series' address or with
  a word like "chapter" or "read" in them), and a chapter's pages from its
  images (the largest set from one folder, including image addresses written
  in the page's scripts).
- **Then a hidden browser**, when the plain page has no chapter list (sites
  built as JavaScript apps): it renders and scrolls the page, and also reads
  the data the page fetched, so a reader that draws only the pages in view
  still gives all of them. It never opens a browser window by itself, and a
  site known to need a window is skipped.
- **A warning** says the chapter numbers and pages are guesses.
- **When nothing works**, the error says what was tried and what the page
  showed: a bot check, an age confirmation, a "not available in your
  country" page, or just no chapter links. The app shows it as the load
  error; the command line lists it under "Site not recognised".
- Tested by `make test`, `make test/demo`, `make test/gui`, and with the
  command line against a small JavaScript test site in the build workspace
  (2 chapters, 4 pages each, only 2 drawn: both CBZs got all 4 pages). Not
  yet run against real unknown sites or as the Windows app.

## v25.2.0-series-folders.22 (2026-11-21)

Commit `5ad636c`, on top of build 21. Adds ReadManga (a.zazaza.me) and the
GroupLe platform it runs on.

- **a.zazaza.me** (ReadManga, Russian): series links and reader links both
  work, for example `https://a.zazaza.me/provojaiuchaia_v_poslednii_put_friren/vol1/1`
  (the whole series loads). Plain HTTP, no browser: the chapter list is in
  the series page, and the images come from the reader page's own script.
  The release's group is the chapter's translators.
- **Found by its pages, not its address**: ReadManga keeps moving to new
  domains, and its sister sites (MintManga, SelfManga, Usagi) run the same
  GroupLe engine, so any page with GroupLe's markup is taken. Only ReadManga
  has been looked at.
- Checked in a browser on a Windows PC (logged out): the Frieren series page
  lists all 147 chapters, chapter pages carry their image lists, and an
  image loads with no cookies or Referer. Not yet checked: this build's own
  download from the site, the sister sites, chapters that need an account.

## v25.2.0-series-folders.21 (2026-11-21)

Commit `8c48712`, on top of build 20. The chapter list shows what became of
each chapter.

- **A mark beside each checkbox**: a green tick when the chapter's file is
  already in the folder (the same name *Skip existing files* looks for) or it
  was saved this session; a spinner while it downloads; a grey dot while it
  waits its turn; an amber (!) when it failed; an amber circled dash when a
  cancel left it unsaved. No mark means no file and no download. Hover a mark
  for its meaning. The marks update live as chapters finish.
- **Pick N unfinished**: a button above the list, shown when chapters failed
  or were cancelled, selects just those, so Download tries them again. It's
  hidden while the series is still downloading.
- The folder is checked for the whole list's series folder, chapter by
  chapter; a volume or one-file run's chapters are marked from this session
  only. The last session's restored download doesn't mark the list.

## v25.2.0-series-folders.20 (2026-11-21)

Commit `8d294e6`, on top of build 19. Each site learns how many pages to
download at once from how fast it answers.

- **Learned level**: a site seen for the first time starts at 4 pages at once
  and doubles while each doubling is at least 25% faster, then settles at the
  fastest level. Every few windows it tries one more and keeps it when that's
  at least 5% faster. Speed is bytes per second, measured only while pages
  are queued.
- **Trouble cuts it**: a 429, a 502/503/504, a Cloudflare 520-524, a timeout or
  a dropped connection halves the level at once, holds off any rise for 30s,
  and keeps the site below the level that had trouble for the rest of the
  run. `site-rate-limits.txt` and the 429 pause still apply on top.
- **Carried over**: `site-parallel.txt`, next to `site-rate-limits.txt`, holds
  one `site: number` line per site, written when downloads end and right after
  a cut. The next run starts there. Edit a number to set a site's start.
- **Shared**: groups of one site running at once share one level.
- **Shown**: each site's bar in the app says how many run at once (*8
  parallel*); the CLI prints a line when a site settles or is cut back.
- Verified by tests only, including a mocked slow site (settles at the 8 it
  can serve) and a mocked site that answers 429 past 6 at once (3 429s in
  1,000 pages, ends at 6). Not yet run against a live site.

## v25.2.0-series-folders.19 (2026-11-21)

Commit `5ef0851`, on top of build 18. The Windows desktop app remembers its
downloads between launches, lists past series, and masks adult titles.

- **Last session**: `history.txt`, next to `gui.json`, keeps the last 100
  series loaded or downloaded, as plain `key: value` lines with a `done` or
  `todo` line per chapter. At the next launch the Activity tab shows the
  series that were in it, under *From last session*, and the newest with
  chapters to do is loaded with them selected, so Download carries on.
  Nothing downloads by itself. *Load to resume* does the same for another one.
- **Past series**: the clock button beside the gear lists them. A series
  opens its page in the browser, its site the site's home page, and Clear
  empties the list.
- **Adult titles**: a title the site rates 18+ (zenko.online) shows as
  *[Adult Title]* until clicked, in the window and the list; the log always
  masks it.
- Tested by `make test`, `make test/demo`, `make test/gui` and in the browser
  mock; not yet run as the Windows app.

## v25.2.0-series-folders.18 (2026-11-20)

Commits `4a90f43` and `2e50e27`, on top of build 17. Adds an age check, on the
Windows desktop app and command line.

- **Age check**: Options > Save has *Age check* and *I am over* 16 or 18
  (saved in `gui.json` as `ageCheck` and `age`); the command line has
  `--age 16|18`. Off, the default, every title loads as before. On, a title
  the site rates above that age is refused before anything is downloaded,
  with a message saying why.
- zenko.online is the first site checked: its API gives each title an age
  rating (`ageLimit`). Its own age gate is only on the website, so without
  the check its 18+ titles download like any other.
- Tested on a Windows PC with this build's command line, title 2779 (rated
  18): refused with `--age 16` (exit 1, no file), downloaded with `--age 18`
  and with no `--age` (7 JPEG pages). Title 1225 (rated 16) downloaded with
  `--age 16`; `--age 17` is refused as invalid. The desktop app's switch is
  covered by tests, not yet by a run on the PC.

## v25.2.0-series-folders.17 (2026-11-21)

Commit `b534d91`. Resizable panes and mouse-wheel scrolling everywhere, in the
Windows desktop app. Includes everything in build 16.

- **Drag to resize**: the gap between the chapter list and the side panel
  makes the side panel wider or narrower, and the log's top edge makes it
  taller or shorter. Each also takes the arrow keys once focused. The sizes
  are remembered for the next launch (`sideWidth` and `logHeight` in
  `gui.json`). The side panel stays at least 280px wide and leaves the
  chapter list 372px.
- **The wheel works anywhere in a pane**: over the series' title or the list
  toolbar it scrolls the chapter list, over a run's summary or the Download
  button it scrolls the Activity tab's chapters, and a run's list that has
  reached its end passes the wheel on to the Activity tab instead of
  stopping it.
- Tested in the browser mock of the app (Chromium, the engine WebView2 uses)
  and by unit tests; not yet run as the Windows app.

## v25.2.0-series-folders.16 (2026-11-20)

Commit `8a64451`. Adds zenko.online, on the Windows desktop app and command
line.

- **zenko.online** (Zenko, Ukrainian): series links and reader links both
  work, for example `https://zenko.online/titles/1225/20377` (the second
  number is a chapter id; the whole series loads). Title, chapters and pages
  come from the site's own open API (`api.zenko.online`), with images from
  `storage.zenko.online`, so no browser opens. The release's group is the
  site's publisher. Untitled chapters are named "Chapter N".
- Tested on a Windows PC with this build's command line: chapter 1 of
  Доктор Стоун from the reader link (45 pages) and chapters 2-3 from the
  series link (24 and 21 pages), all JPEG, no browser opened. Not yet
  checked: the desktop app on zenko, paid or unpublished chapters.

## v25.2.0-series-folders.15 (2026-11-20)

Commits `0722a60` and `845b1b8`. Adds remanga.org, on the Windows desktop app
and command line.

- **remanga.org** (ReManga, Russian): series links and reader links both work,
  for example `https://remanga.org/manga/murim-login_/320521?page=1` (the
  number is a chapter id; the whole series loads). Title, chapters and pages
  come from the site's own open API (`api.remanga.org/api/v2`), so no browser
  opens. Every translation branch is listed, with its group as the release's
  group. Chapters the site marks paid are left out; a price alone isn't paid,
  since it stays on early-access chapters that are free now.
- Untitled chapters are named "Chapter N", so files read
  `Логин Мурим 1 - Chapter 1 [Newlate.WTF].cbz`.
- Recent chapters are WebP; add `webp` to Convert images if a reader needs JPEG.
- Tested on a Windows PC with a test build of `0722a60`'s grabber: chapter 1
  of Логин Мурим (146 pages, all JPEG) and chapters 250-251 (53 and 57 pages,
  WebP), no browser opened. The "Chapter N" naming is covered by tests, not
  yet by a run on the PC.

## v25.2.0-series-folders.14 (2026-11-20)

Commits `b3f6a2a` and `aeb8f7c`. Desktop app changes, on Windows. (Build 13
was a test build of `b3f6a2a` alone; it was never released.)

- **One browser window per series**: on a site that needs a browser
  (joilmang.com, Cloudflare-gated sites), the window opened to load a series
  now stays open for its download, instead of closing and a second one
  opening. It closes when the download ends, on Clear, or when another
  series is loaded. A second download of the same loaded series still opens
  a window of its own.
- **Guess language** no longer trusts the language filter on a site that has
  no language choice: joilmang ignores it, yet the saved `en` named the
  folder `Мир Лидейл [en]`. It now also tags from the language the site's
  page declares (`<html lang="ru">`) when the title is written in that
  language's script, and from Russian letters (Ы Э Ъ); Ы and Э are
  Belarusian too and Ъ Bulgarian.
- Tested on a Windows PC with build 13 (the window change): World of Leadale
  on joilmang loaded and downloaded all 52 chapters with one Chrome window
  for the load and the download, as far as the process log reached.

## v25.2.0-series-folders.12 (2026-11-17)

Commit `a73f88b`. Adds joilmang.com, on the Windows desktop app and command line.

- **joilmang.com** (Russian): series and chapter links both work, for example
  `https://joilmang.com/manga/pererozhdenie-dyadi/1/1`. The site sits behind
  Vercel's Security Checkpoint, which turns away programs with a 429, so it
  opens in a visible browser window that passes the check as a normal visitor's
  browser does; the images then download over plain HTTP and are converted
  from AVIF to JPEG as usual.
- Tested on a Windows PC: chapter 1 (16 pages) and chapter 80 (43 pages) of
  Перерождение Дяди downloaded into CBZs holding real JPEG pages.

## v25.2.0-series-folders.11 (2026-11-15)

Commit `cd05cc5`. The first macOS build of this fork; the code is the same as
build 10.

- **macOS desktop app**: `manga-downloader-gui-v25.2.0-series-folders.11-darwin-universal.zip`,
  one `Manga Downloader.app` for Apple Silicon and Intel Macs, built by the
  fork-only `fork-macos.yaml` workflow on GitHub's macOS runner with the same
  `make build/gui/darwin` that upstream's release uses. It's kept as that
  run's artifact (run 43692104268).
  SHA-256 of the zip: `88163c3986361e0558ecc16b86fca32050d70f10eb8d2bf7789ea925987a61d4`.
- Not signed or notarized, like upstream's: allow the first launch once in
  System Settings > Privacy & Security.
- Not tested yet: it hasn't been run on a Mac.

## v25.2.0-series-folders.10 (2026-11-15)

Commit `d745ffe`. An Android app; the desktop app and command line are the same
as build 8.

- **Android app** (`android/`): shows the desktop app's own window. The Go
  backend runs on the device and serves the window to a WebView inside the app.
  - Runs on 64-bit ARM phones and tablets (arm64-v8a) and on x86_64
    (emulators). Needs Android 7.0 or later.
  - Saves to `Download/Manga` until another folder is picked with Browse….
    Android 11 and later ask once to allow access to all files.
  - Downloads keep going in the background. A notification shows while the app
    runs, and its Quit button stops it. Back puts the app in the background
    instead of closing it.
  - Open folder opens Android's Files app on the folder.
  - Signed with the fork's own key, so later builds install over this one.
- Fixed while testing: the window was blank on Android 11's own WebView
  (Chrome 83), so the Android build compiles the window for Chrome 83 and adds
  `Object.hasOwn`. The backend now uses Android's proxy setting.
- Known limits: sites that need a browser window don't work on Android; the
  update button links to the release instead of installing; the layout is the
  desktop one, which fits a tablet but wasn't adapted for phones.
- Not yet checked: picking a folder in Browse…, the Paste button, Quit in the
  notification, and a real device. The app was checked in an Android 11
  x86_64 emulator (docs/android.md, "What was tested"). To try it on a
  Windows PC, see docs/android.md, "Trying it on a Windows PC".

File: `manga-downloader-v25.2.0-series-folders.10-android.apk` (19.1 MB),
SHA-256 `e9dd72d8ec9cfc0c923c504b8e83476ba69604726183bb4b0f525285ed865493`.

## v25.2.0-series-folders.9 (2026-11-14)

Commit `7448db6`, the same code as build 8.

- **Command line on Android**: `manga-downloader` built for Android arm64
  (Android 7.0 and up) with the Android NDK r28c, to run in Termux. It uses
  Android's own C library, so it can look up site names; a plain Go build
  can't, because Android has no `/etc/resolv.conf`.

## v25.2.0-series-folders.8 (2026-11-14)

Commit `7448db6`.

- **A progress bar per site**: while downloads run, each site that's
  downloading gets a bar above the overall one, reading "site · chapter" with
  that chapter's percentage. Two series from the same site share a bar. While a
  site sits out a 429, its bar counts down.

## v25.2.0-series-folders.7 (2026-11-14)

Commit `113d9b5`.

- **Add chapters to a running series**: selecting more of a downloading
  series' chapters turns Download into "Add N chapters to the queue". They're
  added to that series' group, use the options it started with, and share its
  summary.
- Download is greyed out when the selection has nothing new for the running
  series, and after a run until the selection changes.

## v25.2.0-series-folders.6 (2026-11-14)

Commit `c0b4098`. The first numbered build. It collects everything from the
earlier unnumbered test builds:

- **Series folders** and **Guess language** switches in Options > Save, both
  off by default. Each series is saved in its own `<Series Title>` folder; Guess
  language adds a tag such as ` [ru]` only when the language is known for sure.
- **Portable file and folder names**, valid on Windows, macOS, Linux and
  Android.
- **MangaLib**: `mangalib.org` links work, and the API host that answers is
  used.
- **Faster CBZ packing**: pages are stored as they are instead of being
  compressed again.
- **Per-site rate limits** from `site-rate-limits.txt`, with pauses after a
  429.
- **Download groups**: another series can be loaded and started while
  downloads run; groups from the same site share that site's pace.
