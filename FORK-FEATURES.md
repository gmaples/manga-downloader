# Fork features: where items 4 and 7 live

This fork of elboletaire/manga-downloader keeps two features he declined in
[#531](https://github.com/elboletaire/manga-downloader/issues/531):

- **7, download groups:** several downloads running at once, each with its
  own Cancel and summary, plus a bar for each site.
- **4, marks, missing and dedupe:** chapter status marks, "Download N
  missing", restarts, and duplicate detection with `--dedupe`.

The rule (2026-11-23) is that his files keep their shape. Each feature lives
in fork-owned files, and his files only hold small hooks into them. This map
lists both, so a merge from his master knows which side a change belongs to.

The files marked *(#45)* to *(#48)* come with the fork-split PRs of
2026-11-29.

## 7. Download groups

Fork-owned files:

| File | What it holds |
| --- | --- |
| `gui/groups.go` | The `group` type: one press of Download, with its rows, cancel, summary and the settings it started with |
| `gui/groups_run.go` *(#45)* | `Start`, `run`, `Cancel`, `Shutdown`, `Cancelling`, `Running`, and the per-group `core.Events` renderer |
| `gui/group_rows.go` | A group's chapter rows (`jobFor` and the rest) |
| `gui/sitebars.go` | `SiteBar`: one bar for each site downloading, with its 429 pause |
| `gui/fork_state.go` | `forkState`, the state the fork adds to the Controller (groups first) |
| `gui/app_fork.go` | `GroupDTO`, `SiteBarDTO`, `CancelGroup`, `groupDTO`, `groupsState` *(#46)* |
| `gui/frontend/src/DockRunning.tsx` *(#46)* | The dock while groups run: their progress together, Cancel all, the site bars |
| `gui/groups_test.go`, `gui/groups_helpers_test.go`, `gui/queue_test.go`, `gui/sitebars_test.go` | Tests |

Hooks in his files:

- `gui/controller.go`: the Controller embeds `forkState`, and his `Start`, `run` and events are gone (they live in `groups_run.go`).
- `gui/app.go`: the group fields of `State` (`AddTo`, `Fresh`, `Unchanged`, `Groups`, `Sites`), `OpenFolder(id)`, and `st.Groups, st.Sites = groupsState(c)`.
- `gui/frontend/src/DownloadDock.tsx`: `<Running …/>` while any group runs.
- `gui/frontend/src/ActivityPanel.tsx`: one `GroupSection` per group.

## 4. Marks, missing and dedupe

Fork-owned files:

| File | What it holds |
| --- | --- |
| `gui/marks.go` | `ChapterMarks`: what became of each chapter of the loaded list |
| `gui/tracking.go` | The fork's part of each event: in-flight chapters for the site bars, the marks, history saves, VPN hints |
| `gui/restart.go` | `Restart`: download a group's unfinished chapters again, one row or all |
| `gui/correlate.go` | The app's side of the dedupe events (`Waiting`, `Correlating`, `Correlated`) |
| `gui/permanent.go` | The "delete for good?" question on drives with no Recycle Bin |
| `gui/frontend/src/Marks.tsx` *(#48)* | `ChapterMarkIcon`, the mark lists, the "N missing · N failed · Delete series" line, Download N missing |
| `gui/frontend/src/ActivityRestart.tsx` *(#48)* | Restart N, Resume, a row's Restart, the group's counts line |
| `gui/frontend/src/PermanentDialog.tsx` | The window's "delete for good?" dialog |
| `core/correlate.go` | `Series.Correlate`: duplicates by identical bytes or by the same chapter number |
| `core/download_fork.go` *(#47)* | The fork's `Events` (`forkEvents`), and the dedupe hooks `correlateFor` and `alreadyHave` |
| `packer/match.go` | Finding a chapter number in a file name the way the template writes it |
| `trash/` | Moving files to the Recycle Bin or Trash |
| `cmd/correlate.go`, `cmd/permanent.go` | The CLI's `--dedupe` lines and its y/N question |
| `*_test.go` next to each | Tests (`marks_test.go`, `restart_test.go`, `permanent_test.go`, `correlate_test.go`, `match_test.go`, `trash_test.go`) |

Hooks in his files:

- `core/download.go`: `Events` embeds `forkEvents`; `Download` calls `s.correlateFor(…)` once, and `s.alreadyHave(…)` after his own `--skip-existing` check.
- `cmd/root.go`: the `--dedupe` flag.
- `gui/app.go`: `Permanent` in `State`, and the `marks` and `markNotes` events in `pump`.
- `gui/frontend/src/ChapterPanel.tsx`: `useMarkLists`, `<MarkCounts …/>`, `<DownloadMissingButton …/>`, and `<ChapterMarkIcon …/>` on each row.
- `gui/frontend/src/ActivityPanel.tsx`: `<RestartButtons …/>`, `<GroupCountsLine …/>`, and `<RestartRowButton …/>`.

## Not covered here

These are the fork's other extras:

- Series folders and Guess language;
- history and last-session restore;
- per-site pacing;
- the copies sharing the work (`core/claim.go`);
- Delete series;
- the VPN hint;
- Android;
- the panes.

They are listed in `CHANGELOG.md`, one entry per build.
