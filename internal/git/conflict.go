package git

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"hiedra/internal/i18n"
)

// emptyBlob is git's well-known empty blob id, always available, used as the
// base when both sides added the same path.
const emptyBlob = "e69de29bb2d1d6434b8b29ae775ad8c2e48c5391"

// Segment is a run of the merged file: either text both sides agree on
// (after git's automatic merge) or a conflict with each side's version.
type Segment struct {
	Conflict bool   `json:"conflict"`
	Text     string `json:"text,omitempty"` // when !Conflict
	Ours     string `json:"ours,omitempty"`
	Base     string `json:"base,omitempty"`
	Theirs   string `json:"theirs,omitempty"`
}

// Conflict is everything needed to resolve one conflicted file.
type Conflict struct {
	Path     string    `json:"path"`
	Segments []Segment `json:"segments"`
	// A side is missing when it deleted the file (modify/delete conflict);
	// then only whole-file choices make sense.
	HasOurs   bool `json:"hasOurs"`
	HasTheirs bool `json:"hasTheirs"`
	// When only one side kept the file: what that side changed since the
	// merge base (the whole file if it was added), as a unified diff. It's
	// what would be lost by deleting the file.
	Diff string `json:"diff,omitempty"`
}

// ConflictFor merges the index stages of path again (base, ours, theirs) and
// splits the result into segments.
func (r *Repo) ConflictFor(ctx context.Context, path string) (*Conflict, error) {
	all, err := r.unmerged(ctx, path)
	if err != nil {
		return nil, err
	}
	stages := all[path]
	if len(stages) == 0 {
		return nil, i18n.Errorf("%s has no conflicts", path)
	}
	c := &Conflict{Path: path, HasOurs: stages["2"] != "", HasTheirs: stages["3"] != ""}
	base := stages["1"]
	if base == "" {
		base = emptyBlob
	}
	if !c.HasOurs || !c.HasTheirs {
		kept := stages["2"] + stages["3"] // at most one is set
		if kept != "" {
			d, err := r.read(ctx, "diff", "--no-color", base, kept)
			if err != nil {
				return nil, err
			}
			c.Diff = string(d)
		}
		return c, nil
	}
	// Exit status is the number of conflicts; anything below 128 is fine.
	ok := make([]int, 127)
	for i := range ok {
		ok[i] = i + 1
	}
	merged, err := r.exec(ctx, false, Cmd{
		Args: []string{"merge-file", "-p", "--diff3", "--object-id",
			"-L", "ours", "-L", "base", "-L", "theirs", stages["2"], base, stages["3"]},
		OkExit: ok,
	})
	if err != nil {
		return nil, err
	}
	c.Segments = parseConflictMarkers(string(merged))
	return c, nil
}

// unmerged returns the index stages of each conflicted path among paths:
// "1" base, "2" ours, "3" theirs, mapped to their object ids. A side that
// deleted the file has no stage.
func (r *Repo) unmerged(ctx context.Context, paths ...string) (map[string]map[string]string, error) {
	out, err := r.read(ctx, append([]string{"ls-files", "-u", "-z", "--"}, paths...)...)
	if err != nil {
		return nil, err
	}
	res := map[string]map[string]string{}
	for entry := range strings.SplitSeq(string(out), "\x00") {
		// "<mode> <object> <stage>\t<path>"
		meta, path, ok := strings.Cut(entry, "\t")
		if f := strings.Fields(meta); ok && len(f) == 3 {
			if res[path] == nil {
				res[path] = map[string]string{}
			}
			res[path][f[2]] = f[1]
		}
	}
	return res, nil
}

// ResolveSideCmds resolves conflicted paths wholesale with one side ("ours"
// or "theirs"). Where that side deleted the file, resolving means deleting
// it too (`git rm`); elsewhere its version is checked out and staged.
func (r *Repo) ResolveSideCmds(ctx context.Context, side string, paths ...string) ([]Cmd, error) {
	stage := map[string]string{"ours": "2", "theirs": "3"}[side]
	if stage == "" {
		return nil, i18n.Errorf("unknown side: %q", side)
	}
	stages, err := r.unmerged(ctx, paths...)
	if err != nil {
		return nil, err
	}
	var keep, remove []string
	for _, p := range paths {
		if _, ok := stages[p][stage]; ok || stages[p] == nil {
			keep = append(keep, p) // not conflicted (any more): let git report it
		} else {
			remove = append(remove, p)
		}
	}
	var cmds []Cmd
	if len(keep) > 0 {
		cmds = append(cmds, CheckoutSideCmds(side, keep...)...)
	}
	if len(remove) > 0 {
		cmds = append(cmds, RemoveCmd(remove...))
	}
	return cmds, nil
}

// RemoveCmd deletes paths from the working tree and the index.
func RemoveCmd(paths ...string) Cmd {
	return Cmd{Args: append([]string{"rm", "--"}, paths...)}
}

// parseConflictMarkers splits diff3-style merge output into segments.
func parseConflictMarkers(text string) []Segment {
	var segs []Segment
	var common strings.Builder
	var cur *Segment
	part := "" // which side of the current conflict we're reading
	flush := func() {
		if common.Len() > 0 {
			segs = append(segs, Segment{Text: common.String()})
			common.Reset()
		}
	}
	for _, line := range strings.SplitAfter(text, "\n") {
		if line == "" {
			continue
		}
		marker := strings.TrimRight(line, "\r\n")
		switch {
		case cur == nil && marker == "<<<<<<< ours":
			flush()
			cur, part = &Segment{Conflict: true}, "ours"
		case cur != nil && marker == "||||||| base":
			part = "base"
		case cur != nil && marker == "=======":
			part = "theirs"
		case cur != nil && marker == ">>>>>>> theirs":
			segs = append(segs, *cur)
			cur = nil
		case cur == nil:
			common.WriteString(line)
		case part == "ours":
			cur.Ours += line
		case part == "base":
			cur.Base += line
		default:
			cur.Theirs += line
		}
	}
	flush()
	return segs
}

// SaveResolution writes the resolved content of a conflicted file into the
// working tree. Staging it (MarkResolvedCmd) is left to the caller so the
// git command shows up in the console.
func (r *Repo) SaveResolution(path, content string) error {
	full := filepath.Join(r.Root, filepath.FromSlash(path))
	if rel, err := filepath.Rel(r.Root, full); err != nil || strings.HasPrefix(rel, "..") {
		return i18n.Errorf("path outside the repository: %s", path)
	}
	info, err := os.Stat(full)
	mode := os.FileMode(0o644)
	if err == nil {
		mode = info.Mode().Perm()
	}
	return os.WriteFile(full, []byte(content), mode)
}
