// Copyright (C) 2023-2026 Òscar Casajuana Alonso

package downloadflags

import (
	"github.com/spf13/pflag"

	"github.com/elboletaire/manga-downloader/grabber"
)

// addFork registers the fork's own download flags, which upstream doesn't
// have: the age check, the folder's language tag and dedupe. They're series.yaml
// keys of the fork's library the same way.
func addFork(fs *pflag.FlagSet, s *grabber.Settings) {
	fs.IntVar(&s.Age, "age", 0, "age check: refuse titles a site rates above this age, 16 or 18 (0, the default, loads every title)")
	fs.StringVar(&s.FolderLanguage, "folder-language", "", `with --series-folder, tag the series' folder with this language, as "Title [en]" ("mul" for several, "none" for no tag); without it, a series already in one tagged folder keeps using it, and nothing is guessed`)
	fs.BoolVar(&s.Dedupe, "dedupe", false, "before downloading, move duplicate chapter files in the output directory (same bytes, or the same chapter number under another title or group) to the Recycle Bin or trash, keeping the oldest, and skip the chapter numbers already there; implies --skip-existing")
}
