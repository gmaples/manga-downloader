# Command line guide

Every flag and behaviour of `manga-downloader`, with the [table of all
flags](#options) at the end. For installing it see the
[README](../README.md#installing-the-command-line-tool).

## Usage

~~~bash
manga-downloader [flags] [url] [chapters]
~~~

- `url` is the manga's **index page**, the page that lists all its chapters.
  The URL of a single chapter works too: it resolves to the whole series.
- `chapters` is a comma-separated list of numbers and ranges, such as
  `1,3,5-10`, or `all` for every chapter. Leave it out and the tool asks
  whether to download the whole series, defaulting to "no"; `all` skips the
  question, as cron jobs and Docker runs without a terminal need.
  On mangafire.to, a volume link with no range downloads that volume, without
  the question; give a range, or `all`, for others. A volume link lists one
  language's volumes, so `--language all` there means the linked volume's
  language rather than every language.

Arguments aren't positional, so `manga-downloader 1-50 [url]` works too.
Chapters the site marks as locked (coins, early access or members-only) are
skipped, with a line saying which.

The exit code is 0 when everything asked for was saved (or skipped because
its file already exists, with `--skip-existing`), and 1 when anything
failed: a chapter that couldn't be fetched, named, downloaded or packed, a
volume or bundle that couldn't be packed, or an error before the download.
A bundle is still written without the chapters that failed, and the run
still exits 1. Ctrl+C ends it with 130.

Without a range, the question looks like this:

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../assets/demos/prompt.gif">
  <img alt="The command line asking whether to download every chapter of a series, then downloading them" src="../assets/demos/prompt-light.gif">
</picture>

## Listing a series

`list` prints what a series offers without downloading anything: each
chapter's number, title, language, group, volume and whether it's locked, the
languages and groups `--language` and `--scanlator` take, and the site's
volumes as a `--volumes` value.

~~~bash
manga-downloader list https://mangadex.org/title/a1c7c817-4e59-43b7-9365-09675a149a6f
~~~

`--language` and `--scanlator` filter the listing as they filter a download,
so it shows what the download would take. `--json` prints it as JSON on
stdout, for scripts, with messages and errors on stderr:

~~~json
{
  "title": "Fire Punch",
  "grabber": "Inmanga",
  "chapters": [
    { "id": "87A4882C-1FA2-4162-B335-C1EA75EB477A", "number": 1, "title": "Capítulo 1" }
  ],
  "languages": null,
  "scanlators": null,
  "volumes": ""
}
~~~

A chapter's `id` is the release's ID on the site, left out on sites whose
grabber has none; `language`, `group`, `volume`, `locked` and `unnumbered` are
left out when empty. `group` names the release's groups for display, and
`groups` lists them apart, each one a value `--scanlator` takes (a group's name
can hold a comma, so splitting `group` isn't safe). `languages` and
`scanlators` are `null` when the site doesn't list that filter, else
`{"values": [...], "all": true}`, plus `current`, the value listed when no
filter is set, on sites that list one edition at a time. The desktop app has
no `list`: its chapter panel shows the same listing.

## Language and scanlation group

Some sites, such as MangaDex, list each chapter once per language. Use
`--language` to download only one of them:

~~~bash
manga-downloader --language es https://mangadex.org/title/a1c7c817-4e59-43b7-9365-09675a149a6f 1-10
~~~

On sites that list several languages, `--language all` downloads every one of them.

Some sites host several scanlation groups' versions of the same chapter. By
default every release is kept, and each one is told apart by its group: the
chapter list shows the group, and `{{.Group}}` in `--filename-template` names
it. Use `--scanlator <name>` to keep only one group's releases (the name is
matched ignoring case; an unknown one lists the groups the series has), or
`--scanlator all` for every group, which is the same as the default. Releases
that name no group are left out whenever a group is selected.

The default file name adds the release's group in brackets when it names one
(`One Piece 5 - Chapter 5 [Alpha]`), so each release keeps its own file. A
template without `{{.Group}}` only tells the releases apart by a version
suffix (`v2`, `v3`…), in no particular group order.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../assets/demos/groups.gif">
  <img alt="The command line downloading a series with several scanlation groups per chapter, with the group in brackets after each title and a long title cut with an ellipsis, then again with --scanlator keeping one group's releases" src="../assets/demos/groups-light.gif">
</picture>

Manga Plus publishes **one edition per language**, and their chapter lists
differ: some list the whole series, others only a handful of chapters. A URL
points at one edition, and `--language` downloads another one instead
(`--language en` on a Spanish URL downloads the English edition).

Anime-Sama also lists **one edition per URL**: a series' scans, its specials or
colour edition (`scan_special`, `scan_noir-et-blanc`...) and each language (`vf`,
`va`) are separate lists. A series page downloads its first scan edition and
names the others; paste an edition's URL for it, and `--language va` (or `en`)
on a French URL downloads the English edition when the site has one.

## Bundling and output format

`--bundle` packs every chapter you asked for into one file, with a folder per
chapter inside, and `--format` picks what's written: CBZ (the default), CBR,
EPUB, PDF, or `raw` for plain image folders. EPUB pages turn right to left
unless `--reading-direction ltr` says otherwise; for PDF, `--reading-direction`
sets the viewer preference (`/Direction`) that orders two-page spreads in
readers that honour it. PDF pages are sized at 1 pixel = 1 point (roughly
50×74 cm for a typical scan, scaled down only above the 14,400 pt PDF 1.4
limit).

~~~bash
# all chapters in a single CBZ, one folder per chapter inside it
manga-downloader --bundle [url] 1-8

# CBR archives instead of CBZ files, for readers that prefer RAR
manga-downloader --format cbr [url] 1-8

# plain image folders instead of CBZ files
manga-downloader --format raw [url] 1-8

# EPUB e-books, read left to right (western comics)
manga-downloader --format epub --reading-direction ltr [url] 1-8

# PDF files
manga-downloader --format pdf [url] 1-8
~~~

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../assets/demos/bundle.gif">
  <img alt="The same chapters downloaded with --bundle, packed into a single CBZ file" src="../assets/demos/bundle-light.gif">
</picture>

## Volumes

`--volumes` packs one file per volume. `auto` uses the volumes the site files
chapters under (not every site lists them); otherwise give the chapters of each
volume, separated by slashes, in the chapter range syntax:

~~~bash
manga-downloader --volumes 1-7/8-16 [url] 1-20
~~~

That writes `Series Vol. 01 (1-7).cbz` and `Series Vol. 02 (8-16).cbz` (`.cbr`
with `--format cbr`, `.epub` with `--format epub`, `.pdf` with `--format pdf`), with a folder per chapter
inside (multi-chapter PDFs add chapter outline bookmarks). The parentheses list the chapters in the file as runs of the site's list
(`(1-10,13-28)` when 11 and 12 aren't in the volume, `(1,3)` when 2 failed), so
two groupings of one volume number don't collide. Chapters 17 to 20, outside
every volume, get one file each. The chapters argument still picks what's
downloaded: a volume holds only the chapters of it you asked for. A group can give
its volume number with `N:`, and the groups after it count on from there:

~~~bash
manga-downloader --volumes 16:112-114/115-118 [url] 112-118
~~~

That's volumes 16 and 17. An empty group also skips a number (`1-7//20-30` has
no volume 2), and `--volumes` can't be combined with `--bundle`.

`parts` packs the parts of a chapter (the releases sharing its number, group and language,
like 19-① and 19-②) into one file named after the chapter, with a folder per part:

~~~bash
manga-downloader --volumes parts [url] 18-19
~~~

That writes `Series 19 - Chapter 19 [Group].cbz` next to the chapters without parts.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../assets/demos/volumes.gif">
  <img alt="The command line downloading thirteen chapters with --volumes auto, packed into one CBZ file per volume" src="../assets/demos/volumes-light.gif">
</picture>

## Image conversion

Most e-readers can't display AVIF, so a chapter with AVIF pages looks empty on
the device even though the download succeeded. **AVIF pages are converted to
JPEG by default.** WebP renders fine in phone apps but is unreliable on e-ink,
so converting it is opt-in:

~~~bash
manga-downloader --convert-images avif,webp [url] 1-10   # strict e-ink setup
manga-downloader --convert-images none [url] 1-10        # keep pages untouched
~~~

JPEG, PNG and GIF pages are never re-encoded by `--convert-images`. If a page
fails to convert, it's kept as it was and a warning is shown, so the rest of the
chapter isn't lost.

`--compress` is for file size instead: it re-encodes JPEG, PNG, WebP and AVIF
pages to JPEG, but only when the JPEG comes out smaller, and keeps the original
otherwise (flat artwork is often smaller as a PNG). GIF pages are left alone,
since re-encoding one keeps only its first frame. It works with any
`--convert-images` value, and doesn't resize pages. A format `--convert-images`
asks for is always converted, whatever the size.

`--jpeg-quality` (1-100, default 90) sets the quality of every page written as
JPEG, by `--convert-images` and `--compress` alike. JPEG pages only shrink
noticeably at a lower quality, so `--compress --jpeg-quality 70` is the setting
to try on a JPEG-heavy site; at 90 most of them come out bigger and are kept.

EPUB is an exception, since readers can't show AVIF at all: AVIF pages are
always converted for it, even with `--convert-images none`. A page an EPUB can't
show (anything but JPEG, PNG, GIF or WebP, such as an AVIF that failed to convert)
is left out with a warning instead of being kept.

PDF converts both AVIF and WebP pages to JPEG automatically (even with
`--convert-images none`), embeds JPEG directly and PNG/GIF losslessly
(animated GIFs keep only their first frame), and skips unreadable pages with a
warning.

> [!NOTE]
> The AVIF decoder is embedded as WebAssembly, so you don't need to install any
> system library. It's slower on the 32-bit builds (`linux-386` and
> `windows-32bit-legacy`), so use `--convert-images none` there if speed
> matters.

## Skipping pages

Scanlation groups often reserve a page or two of every chapter for their own
credits or ads. `--skip-pages` drops them, using the same range syntax as the
chapter argument, applied to each chapter's pages:

~~~bash
manga-downloader --skip-pages 2 [url] 1100-1110       # just the credits page
manga-downloader --skip-pages 2,5-7 [url] 1100-1110   # several at once
~~~

Pages count from 1, and **negative positions count backwards from the end of
the chapter**: `-1` is its last page, `-3--1` the last three. They're resolved
per chapter, so `-1` means each chapter's own last page however long it is:

~~~bash
manga-downloader --skip-pages 2,-1 [url] 1100-1110    # one at each end
~~~

The pages are dropped **before** they're downloaded, so they cost no time or
bandwidth, and a page that's broken on the site's end can't fail the chapter
around it — which is the only way to download a chapter whose page 404s.

The archive is still numbered `000`, `001`, … in order, with no holes left by
the skipped pages. A position the chapter doesn't have is ignored.

> [!TIP]
> Both `--skip-pages -1` and `--skip-pages=-1` work: the value right after the
> flag is taken verbatim, dash and all. Use the `=` form if a shell or a
> wrapper script trips on the leading dash.

## File names

Use `--filename-template` to change file names. It takes a
[Go text/template][go template] string, and the default is:

~~~
{{.Series}} {{.Number}} - {{.Title}}{{if .Group}} [{{.Group}}]{{end}}{{if gt .Version 1}} v{{.Version}}{{end}}
~~~

`{{.Title}}` is the chapter's label: its title, or `Chapter 12` when the site
gives none. `{{.SiteTitle}}` is the site's own title alone, empty when it gives
none and for a volume or a bundle.

`{{.Group}}` is the scanlation group that made the release (empty when the site
doesn't say). A volume or a bundle gets its group only when all of its chapters
were made by the same one, so mixed groups leave it empty.

`{{.Version}}` counts the files that would share a name, so the second one is
`X v2`, the third `X v3`, and so on. A template that leaves it out still gets
the suffix when names collide, so `{{.Series}} {{.Number}} [{{.Group}}]` never
overwrites a release. `{{.Volume}}` is the volume number (0 when the site
doesn't say); `{{printf "%02d" .Volume}}` pads it.

Volume files (`--volumes`) get their own default name while the template is
left as is:

~~~
{{.Series}} Vol. {{printf "%02d" .Volume}}{{if .Number}} ({{.Number}}){{end}}{{if .Group}} [{{.Group}}]{{end}}{{if gt .Version 1}} v{{.Version}}{{end}}
~~~

A custom template names them too, with `{{.Number}}` being the runs the volume
holds (`1-7`, or `1-10,13-28` when it has a gap) and `{{.Title}}` `Vol. 01`.
`{{.Number}}` is empty for a volume a site serves whole (a mangafire.to volume
link), which holds no chapter numbers.

`pad` zero-pads a number's whole part and keeps its decimals: `{{pad .Number 4}}`
is `0005` for chapter 5 and `0010.5` for 10.5. This template, for instance,
names chapters with a padded label, the way older versions named MangaDex
downloads (with `Capítulo` in place of `Chapter` for InManga):

~~~
{{.Series}} {{.Number}} - Chapter {{pad .Number 4}}{{if .SiteTitle}} {{.SiteTitle}}{{end}}{{if .Group}} [{{.Group}}]{{end}}{{if gt .Version 1}} v{{.Version}}{{end}}
~~~

## Series folders

`--series-folder` saves each series in a folder named after its title inside
the output folder, created when it's missing. The name is made safe for every
system (characters Windows refuses are replaced, and a name that's too long is
shortened in the middle), so later runs of the series land in the same folder,
which `--skip-existing` then checks. *Series folders* in the app's options is
the same switch.

When there's no `<title>` folder yet but exactly one `<title> [xx]` folder,
where `xx` is a language tag such as `ru`, `pt-BR` or `mul` (as earlier
builds of this fork named them), that folder is used instead. Nothing is
guessed: with no such folder, or more than one, the folder is `<title>`.

~~~bash
manga-downloader --series-folder --skip-existing -o ~/Manga "<series url>" all
~~~

`--folder-language <tag>` names the folder's language tag yourself:
`--folder-language ru` saves into `<title> [ru]`, `mul` stands for several
languages, and `none` saves into `<title>` even when a tagged folder is
there. It's read only with `--series-folder`, and a value that isn't a
language tag (`English`) is refused before anything is fetched. The app has
no control for it, as it never tags a one-off download.

## Library

`manga-downloader library` downloads what's missing of every series listed in
`series.yaml`, next to the app's `gui.json` (`%AppData%\manga-downloader\` on
Windows, `~/.config/manga-downloader/` on Linux, `~/Library/Application
Support/manga-downloader/` on macOS), or in the file given after it. Each series
gets every chapter, into its own folder (`--series-folder`), skipping the files
already there (`--skip-existing`).

~~~yaml
defaults:
  output-dir: J:\Manga   # a full path: ~ isn't expanded here
  format: cbz
series:
  - url: https://mangadex.org/title/a1c7c817-4e59-43b7-9365-09675a149a6f/one-piece
    language: en
  - url: https://zenko.online/titles/1225
    folder-language: uk   # written by the first run
~~~

- **Keys:** `defaults` and each entry take every long option of a download
  but `--delete-series`, `--force` and `--version`, without the dashes
  (`output-dir`, `format`, `language`, `scanlator`, `volumes`, `skip-pages`,
  `filename-template`, `bundle`, `series-folder`, `folder-language` and the
  rest of the options table), and read each value as the option reads it on
  the command line. An unknown key, or a
  value of the wrong kind, fails that entry, naming its line, and the other
  entries are updated; in `defaults` it fails every entry. A file that isn't
  YAML, or holds a second document after a `---` line, stops the run before
  anything is fetched.
- **Quoting:** a value can be written as it is, in single quotes or in double
  quotes, as YAML reads them. A Windows path is best as it is
  (`output-dir: J:\Manga`) or in single quotes (`'J:\Manga'`): in double quotes
  a backslash starts an escape, so `"J:\Manga"` doesn't read, and has to be
  `"J:\\Manga"`. In single quotes an apostrophe is written twice
  (`scanlator: 'Kaguya''s Team'`); the program writes a value with an
  apostrophe that way.
- **One series in two languages:** the same url can be listed twice with a
  different `language` each; each entry is its own series, with its own
  folder. The same url and language twice is refused (the second entry fails).
- **Precedence:** an entry's keys win over the command line's flags, which win
  over `defaults`. With no `output-dir` anywhere, `-o` (or its default, the
  current folder) is used.
- **Docker:** the image always passes `-o /downloads`, so there every series
  saves under `/downloads`, whatever `defaults: output-dir` says; an entry's
  own `output-dir` still wins, and must be a path inside the container. Give
  the file's path in the container:
  `docker run --rm -it -v "$PWD:/downloads" elboletaire/manga-downloader library /downloads/series.yaml`.
- **Series folders:** on unless an entry or `defaults` says
  `series-folder: false`. A library update always skips the files already
  there, so `skip-existing: false` fails its entry.
- **Folder language:** an entry with no `folder-language` (or an empty one)
  gets one at its first update with chapters to read, written into that
  entry, once. The series' own language comes first: the chapters'
  languages, the language filter, the site's languages, the page's declared
  language or the title's letters. So a second series of the same title in
  another language gets a folder of its own (`One Piece [es]` next to
  `One Piece [en]`), never the first one's. When nothing tells the language,
  a folder of the series already there gives it (its `[xx]`, or `none` for an
  untagged folder), so existing files are found, else `none`. A series whose
  chapters are all locked guesses nothing yet. A written value is never
  changed. Writing that line is the only change made to the file: comments,
  order and spacing stay.
- **Failures:** a series that fails (the site down, a bad value, a typo) is
  reported, and the next one goes on. The run ends with a summary of each series (saved,
  already there, failed), and exit code 1 when anything failed.
- **Checks:** the run doesn't wait for a person. A site whose check a
  headless browser can't pass (a Cloudflare challenge) fails its series at
  once instead of opening a browser window, and so does a page waiting for
  you to solve a puzzle. Download that series once on its own to pass the
  check, then update again: the browser keeps a passed check's cookies for
  later runs, for as long as the site lets them last. A site that always
  opens a window still opens it, and passes the checks it passes by itself.

`library --list` prints each entry and the settings it would download with,
saying where each came from, without downloading anything.

The desktop app's Library tab shows the same file as a list to add to, edit
and update (see the app guide's *Library* section).

~~~bash
manga-downloader library
manga-downloader library --list ~/my-series.yaml
manga-downloader library --format epub
~~~

## Skipping existing files

`--skip-existing` leaves out a chapter, volume or bundle whose file is already
in the output folder, before its pages are fetched. It looks for the file's
plain name (without a ` v2` suffix), usually without a request to the site, and
never overwrites anything: to download a broken or partial file again, delete
it first. It assumes the template tells chapters apart: one that names only the
series would skip every chapter after the first. To keep a folder up to date,
run it from cron:

~~~bash
0 6 * * * manga-downloader --skip-existing -o ~/Manga/Series "<series url>" all
~~~

`--dedupe` (which turns `--skip-existing` on too) also tidies the folder first
and recognises a chapter saved under another name, when chapters are packed one
file each (not `--bundle`, not `--volumes`, not `--format raw`):

- **The same bytes** under two names are one chapter: the older file is kept.
  Two names that give different chapter numbers are kept apart even then (a
  site may serve one placeholder for every locked chapter).
- **The same chapter number** in two files is one chapter, whatever their
  title or group: an earlier download made before the site renamed its
  chapters, another group's release, or a ` v2` copy. The older file is kept.
  The number is read from the name the template gives it: what comes before
  `{{.Number}}` (the series), the number, and what follows it up to the title,
  so a template that writes the title before the number turns this off.
- The other copies go to the **Recycle Bin** on Windows, the Trash on macOS
  (`~/.Trash`) and the freedesktop.org trash elsewhere
  (`~/.local/share/Trash`), each printed with the file it duplicates. On a
  Windows drive with no Recycle Bin (a memory card or USB stick, a network
  share) they would be deleted for good, so the program asks first, once, with
  the count and size: `[y/N]`, and only `y` or `yes` deletes them. With no
  terminal to ask at, or under the progress bars (pipe the output, `| cat`, to
  be asked), it keeps them and says so. On macOS and Linux a file on another
  drive than the trash stays and is reported.
  A file another copy of the program is writing (with a `.downloading` file
  next to it) is left alone.
- It prints what it's doing as it goes: how many files it's looking at, how
  many of the files that share a size it has compared (every 50), each file
  moved as its batch of 100 reaches the trash, and how many of the total have
  gone. A Windows batch is one Recycle Bin call.
- A chapter whose number is in the folder is then not downloaded again, and
  of several releases of one missing number only the first listed is
  downloaded.

<picture>
  <source media="(prefers-color-scheme: dark)" srcset="../assets/demos/skip-existing.gif">
  <img alt="The command line downloading five chapters, then the same series with --skip-existing: the five are listed as skipped and three new ones are downloaded" src="../assets/demos/skip-existing-light.gif">
</picture>

**Several copies at once.** While a chapter downloads, a file named after it with `.downloading` added (`Series 12 - Title.cbz.downloading`) sits next to where it will be saved, and goes once the chapter is saved or has failed. Another copy of the program downloading into the same folder waits for that chapter instead of downloading it too, then skips it once its file is there, or downloads it if the first copy failed. A `.downloading` file left by a copy that was closed mid-chapter is ignored after 2 minutes; it can be deleted by hand. Volumes and single-file downloads aren't covered.

## Sites without built-in support

A site none of the built-in handlers knows is read by the generic reader. It looks for the series' chapter list in the page's links (the largest set of links that differ only in a number, under the series' address or with a word like "chapter" or "read" in them) and for a chapter's pages in its images (the largest set served from one folder). When the plain page has no chapter list, as on sites built as JavaScript apps, it renders the page in a hidden browser, scrolls it, and reads that, along with the data the page fetched. It never opens a browser window by itself.

A site that needs a real browser gets one in the background. When a site needs a window, it opens off the screen and only comes on screen when its check waits for you (the page hasn't loaded after 10 seconds). The browser keeps its profile between runs, in your cache folder under `manga-downloader/browser`, so a check passed once is skipped until it expires; several programs running at once each get their own (up to 4, then a throwaway one).

The chapter numbers and pages it finds are guesses, and a warning says so: check the first chapter before downloading a whole series. When it finds nothing, the error lists what it tried and what it saw, for example a bot check, an age confirmation, or a page that says the site isn't available in your country.

## Rate limits

When a site answers 429 Too Many Requests, the downloader slows down for that site and remembers it. It writes a line such as `mangalib.org: 1s` to `site-rate-limits.txt` in the download root (`--output-dir`). Every later request to that site, in this run and the next ones, waits at least that long after the previous one.

After a 429, every download from that site pauses: 15s after the first one, then 1.5 times longer after each further one, up to 5m. Only the pages that got the 429 are fetched again, so the chapter's file is still complete. A site's time also grows 1.5 times on each 429, up to 5m. A page that still gets a 429 after the 5m pause fails, and so does its chapter. The time comes back down as well: after 5m of downloads from the site with no 429, it's divided by 1.5 and saved, again after each further 5m, and once it would drop below 1s the site's line is taken out of the file. A time you wrote by hand comes down the same way. A site listed on two lines is read from the first, the one the program rewrites, with a warning about the other.

When several copies run at once on one download folder (two app windows, or the app and the command line), they share each site's pace through `site-pace.txt`, next to `site-rate-limits.txt`: the time between requests holds over all their requests together, and a 429 one copy gets pauses the others too. Each copy still learns its own level. The program rewrites that file as it runs, so leave it alone; it can be deleted when no copy is running.

The file is plain text and can be edited: one `site: time` line per site, with times such as `500ms`, `15s` or `1m30s`, and `#` for comments. A site's line replaces any pacing built into the downloader for it. Because the file sits next to your series, it travels with the folder or card to another device.

### How many downloads run at once

Each site also learns how many of its pages to download at once. When it settles or is cut back, a line says so, such as `mangadex.org settled at 8 downloads at once`. A site seen for the first time starts at 4 and doubles (8, 16, 32, up to 50) as long as each doubling makes it at least 25% faster, then goes back to the fastest level and stays there. Every so often it tries one more and keeps it when that's at least 5% faster. Speed is measured in bytes per second over a few seconds at a time, and only while more pages are waiting than are running, so the last pages of a run teach it nothing.

When a site struggles (a 429, a 502, 503 or 504, a Cloudflare 520-524, a timeout or a dropped connection), its level is halved at once, no rise is tried for 30s, and for the rest of the run it stays below the level that had the trouble. The 429 pause and the time in `site-rate-limits.txt` above still apply, so the level never makes requests go out faster than that file allows. The concurrency limits still apply too (`--concurrency` chapters, `--concurrency-pages` pages each).

The level is shared by every download from the site that runs at once, and it's saved in `site-parallel.txt`, next to `site-rate-limits.txt`, as one `site: number` line per site (for example `mangadex.org: 8`). It's written when the downloads end and right after a cut, and only for a site whose level moved. The next run starts from it. The file is plain text: change a number to make that site start there, or remove its line to have it learned again.

### Deleting a series (`--delete-series`)

`--delete-series` takes the series' chapter files out of the output directory instead of downloading: the files whose names give a chapter number of this series, whatever their title or group (as `--skip-existing` reads them). Other series' files stay. Any range argument is ignored.

```bash
manga-downloader https://mangadex.org/title/... --delete-series -o ~/Manga
```

They're moved, 100 at a time with a count, into `[Empty Me]/<series>` inside the output directory, for you to look through and empty yourself; a name already there gets ` (2)`. With `--force` they go to the Recycle Bin (the Trash on macOS and Linux) instead, as the app's *Delete series* does, and `--force` is refused unless the program runs elevated (an administrator prompt on Windows, root elsewhere). On a drive with no Recycle Bin, `--force` would delete them for good, so it asks `[y/N]` first; with no terminal, or any answer but `y`, nothing is deleted and it exits 1. It exits 1 when a file couldn't be moved.

### Other servers for a page (`site-mirrors.txt`)

Some sites serve their pages from more than one server, and a page can be missing from one of them (mangalib's main image server answers 400 for some old pages that its second server has). `site-mirrors.txt`, next to `site-rate-limits.txt`, names the servers to try when a page fails, one line per server:

```
img2.imglib.info: img3.cdnlibs.org, img3.cdnrulib.link
```

A page whose address is on the host before the colon, and that still fails after its retries, is fetched from each host after it in turn, with the same path, until one works. Nothing is built in: a host the file doesn't list has no fallback, and the downloader never writes the file. Lines starting with `#` are comments. A page got from another server is noted in the log.

## Environment variables

| Variable                           | Description                                                   |
| ---------------------------------- | ------------------------------------------------------------- |
| `HTTPS_PROXY`, `HTTP_PROXY`        | Proxy for the downloads: `http://`, `https://` or `socks5://` |
| `NO_PROXY`                         | Hosts that skip the proxy, comma-separated                    |
| `MANGAPLUS_SECRET`                 | Anonymous device secret to use for Manga Plus                 |
| `MANGA_DOWNLOADER_NO_UPDATE_CHECK` | `1` skips the update check of `version` and `--version`       |

**A proxy** reaches sites that answer only some countries, like the Japanese
publishers that block requests from abroad. Sites read through a browser don't
use it yet.

```bash
HTTPS_PROXY=socks5://127.0.0.1:1080 manga-downloader <url>
```

**Manga Plus** answers the complete chapter list only to an app client, which
authenticates with an anonymous device secret. manga-downloader registers one
on first use and caches it in `manga-downloader/mangaplus-secret` inside your
user config folder (`$XDG_CONFIG_HOME` or `~/.config` on Linux,
`~/Library/Application Support` on macOS, `%AppData%` on Windows): no account is
ever needed. Secrets are 32 lowercase hexadecimal characters, and anything that
isn't one is treated as absent — so exporting a malformed `MANGAPLUS_SECRET`,
or deleting the cached file, makes the next run register a fresh device, as
does a cached secret the API stops accepting. Export a valid
`MANGAPLUS_SECRET` to reuse a secret registered elsewhere, such as the one of a
device with your Manga Plus subscription.

In **Docker**, the cached secret lives inside the container and is lost with
it, so every run registers a new device. To keep one, either pass it with
`-e MANGAPLUS_SECRET=...`, or mount your own config folder so the container
shares the secret of your local install (create the folder first, or Docker
creates it owned by root):

~~~bash
mkdir -p ~/.config/manga-downloader
docker run --rm -it -v "$PWD:/downloads" \
    -v ~/.config/manga-downloader:/home/manga/.config/manga-downloader \
    elboletaire/manga-downloader [url] [chapters]
~~~

`manga-downloader version` (and `--version`) prints the version and checks for
a newer release, asking our update server with the program, its version, your
OS and architecture, and your system's language. If the server doesn't answer,
it asks GitHub directly. The server runs on Cloudflare, which sees your IP
address like any web host; only a hash of it, salted with a key deleted monthly,
is kept, to count monthly users. Set `MANGA_DOWNLOADER_NO_UPDATE_CHECK=1` to skip
the check.

## Options

| Flag                  | Short | Description                                                    | Default        |
| --------------------- | ----- | -------------------------------------------------------------- | -------------- |
| `--output-dir`        | `-o`  | Folder to write the downloaded files to (created if missing)   | current folder |
| `--bundle`            | `-b`  | Bundle all chapters into a single file                         | off            |
| `--volumes`           |       | One file per volume: `auto`, `parts`, `1-7/8-16`               | off            |
| `--format`            | `-f`  | Output format: `cbz`, `cbr`, `raw`, `epub` or `pdf`            | `cbz`          |
| `--reading-direction` |       | Reading direction for EPUB (page turns) and PDF (two-page spreads): `rtl` or `ltr` | `rtl` |
| `--filename-template` | `-t`  | Template for the file names                                    | [see File names](#file-names) |
| `--language`          | `-l`  | Only download the specified language                           | site default   |
| `--scanlator`         | `-s`  | Only download the specified scanlation group (or `all`)        | `all`          |
| `--convert-images`    |       | Formats to JPEG: `avif`, `webp` or `none`                      | `avif`         |
| `--compress`          |       | Re-encode pages to JPEG when that's smaller (not GIF)          | off            |
| `--jpeg-quality`      |       | JPEG quality of re-encoded pages (1-100); lower shrinks JPEG pages more | `90`           |
| `--skip-pages`        |       | Pages to exclude from every chapter (`-1` is the last)         | none           |
| `--series-folder`     |       | Save each series in a folder named after it inside the output folder | off      |
| `--folder-language`   |       | With `--series-folder`, tag that folder `<title> [tag]` (`mul`, or `none` for no tag) | none |
| `--skip-existing`     |       | Skip chapters, volumes or bundles already in the output folder | off            |
| `--dedupe`            |       | Move duplicate chapter files to the trash first, and skip chapter numbers already there (implies `--skip-existing`) | off            |
| `--age`               |       | Refuse titles a site rates above this age: `16` or `18`        | off            |
| `--concurrency`       | `-c`  | Number of chapters downloaded at once (max 5)                  | 5              |
| `--concurrency-pages` | `-C`  | Number of pages downloaded at once per chapter (max 10)        | 10             |
| `--retry`             | `-r`  | Retries per failed page (max 3, `0` disables retrying)         | 1              |
| `--browser-visible`   |       | Always show the browser window (rarely needed)                 | off            |
| `--json`              |       | `list` only: print the listing as JSON on stdout               | off            |
| `--version`           | `-v`  | Show version information                                       |                |

Run `manga-downloader help` to list them in your terminal.

Some sites cap the concurrency lower, because their image servers refuse
requests that come too fast; a lower value still applies there. Pages refused
for coming too fast (a 429) are retried after the wait the server asks for, up
to a minute.

[go template]: https://pkg.go.dev/text/template
