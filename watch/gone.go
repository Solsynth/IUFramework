package watch

import (
	"context"
	"os"
	"path/filepath"
	"slices"

	"src.solsynth.dev/islandui/iuf/internal/statid"
)

// Gone is the identity of a watched file that went away, as the watch last
// saw it, for FindRenamed: the watch that reports a file removed hands it
// to whoever follows the file, which may find it where another app
// renamed it, as a look at the file after the batch came may be too late.
type Gone struct {
	id fileWatchID
	ok bool
}

// Identify returns the identity of the file info describes, for
// FindRenamed, with its identity fixed as it is now (StatIdentity).
func Identify(info os.FileInfo) Gone {
	id, ok := fileWatchIdentity(statid.Identity(info))
	id.typ = info.Mode().Type()
	return Gone{id, ok}
}

// FindRenamed returns the path of the file in dir that one of ids
// identifies, the first of ids that one does, or "".
func FindRenamed(dir string, ids []Gone) string {
	raw := make([]fileWatchGone, len(ids))
	for i, g := range ids {
		raw[i] = fileWatchGone{g.id, g.ok}
	}
	return findRenamed(dir, raw)
}

// findRenamed is FindRenamed for what the watch itself saw of the file.
func findRenamed(dir string, ids []fileWatchGone) string {
	if !slices.ContainsFunc(ids, func(id fileWatchGone) bool { return id.ok }) {
		return ""
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return ""
	}
	found, at := "", len(ids)
	for _, entry := range entries {
		info, err := entry.Info()
		if err != nil {
			continue
		}
		id := fileWatchEntryOf(info).id
		for i, want := range ids[:at] {
			if want.ok && want.id == id {
				found, at = filepath.Join(dir, entry.Name()), i
				break
			}
		}
	}
	return found
}

// Result is a batch of changes from NextResult: the events, and what a
// watched file that the batch removed was, for FindRenamed.
type Result struct {
	Events []FileEvent
	Gone   Gone
	Err    error
}

// NextResult is Next, with the identity of the watched file when the batch
// removes it, for FindRenamed.
func (w *FileWatcher) NextResult(ctx context.Context) Result {
	r := w.next(ctx)
	return Result{Events: r.events, Gone: Gone{r.gone.id, r.gone.ok}, Err: r.err}
}
