package brain

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

// indexFooter tells the agent how to read what the index only lists.
const indexFooter = "Open the note files you need; use `mobiai brain show <id>` or `mobile_get` if you can't read files."

// indexSlack covers the different lengths of the Active Decisions message,
// which is only chosen once the decisions that fit are known.
const indexSlack = 32

// renderIndexed renders the context in index mode, used when the full
// document is over limit: header, stack, rules and warnings as usual; the
// full text of the active decisions that fit, newest first (one that
// doesn't fit is skipped, and older, smaller ones are still tried); and
// one index line for every other note. The index itself is never cut —
// hiding notes would be worse than going over the limit.
func (d contextDoc) renderIndexed() string {
	var candidates []MemoryEntry
	if included(d.include, "decisions") {
		for _, e := range d.groups["decisions"] {
			if isActiveDecision(e) {
				candidates = append(candidates, e)
			}
		}
	}
	sort.SliceStable(candidates, func(i, j int) bool {
		a, b := candidates[i], candidates[j]
		if a.Get("date") != b.Get("date") {
			return a.Get("date") > b.Get("date")
		}
		return a.Get("id") > b.Get("id")
	})

	inFull := map[string]bool{}
	budget := d.limit - len(d.composeIndexed(nil, inFull, len(candidates))) - indexSlack
	var full []MemoryEntry
	for _, e := range candidates {
		var entry strings.Builder
		writeEntry(&entry, e)
		cost := len(entry.String()) + 1 - len(indexLine(e, d.now)) - 1
		if cost > budget {
			continue
		}
		budget -= cost
		full = append(full, e)
		inFull[e.Get("id")] = true
	}
	return d.composeIndexed(full, inFull, len(candidates))
}

// composeIndexed lays out an index-mode document with the given notes in
// full and every other included note as an index line, grouped by folder.
// active is how many active decisions there are, shown in full or not.
func (d contextDoc) composeIndexed(full []MemoryEntry, inFull map[string]bool, active int) string {
	var b strings.Builder
	d.writeTop(&b)
	if included(d.include, stackSection) {
		writeStackSection(&b, d.scan)
	}
	if included(d.include, rulesSection) {
		writeRulesSection(&b, d.cfg)
	}

	if included(d.include, "decisions") {
		b.WriteString("## Active Decisions\n\n")
		kb := d.limit / 1024
		switch {
		case active == 0:
			fmt.Fprintf(&b, "_The Brain context is over %d KB, so notes are listed in the index below; there are no active decisions to show in full._\n\n", kb)
		case len(full) == active:
			fmt.Fprintf(&b, "_The Brain context is over %d KB, so only active decisions are shown in full; every other note is listed in the index below._\n\n", kb)
		case len(full) == 0:
			fmt.Fprintf(&b, "_The Brain context is over %d KB and the index alone fills it, so none of the %d active decisions fits in full: find them under decisions/ in the index below._\n\n", kb, active)
		default:
			fmt.Fprintf(&b, "_The Brain context is over %d KB: %d of the %d active decisions fit in full, newest first; the rest, and every other note, are in the index below._\n\n", kb, len(full), active)
		}
		for i, e := range full {
			if i > 0 {
				b.WriteString("\n")
			}
			writeEntry(&b, e)
		}
		if len(full) > 0 {
			b.WriteString("\n")
		}
	}

	b.WriteString("## Index\n\n")
	b.WriteString("_One line per note, grouped by folder. Each line ends with `→ <id>`: the note's file is `.mobiai/brain/memories/<folder>/<id>.md`._\n\n")
	for _, section := range renderOrder() {
		if !included(d.include, section) {
			continue
		}
		heading := false
		for _, e := range d.groups[section] {
			if inFull[e.Get("id")] {
				continue
			}
			if !heading {
				folder := sectionDir(section)
				if folder == "" {
					folder = section
				}
				fmt.Fprintf(&b, "### %s/\n\n", folder)
				heading = true
			}
			b.WriteString(indexLine(e, d.now))
			b.WriteString("\n")
		}
		if heading {
			b.WriteString("\n")
		}
	}
	b.WriteString(indexFooter + "\n\n")

	if included(d.include, warningsSection) {
		writeWarningsSection(&b, d.scan)
	}
	return b.String()
}

// isActiveDecision reports whether a decision counts as a project rule and
// gets its full text in index mode. An unconfirmed decision doesn't (no one
// else has reviewed it yet), nor does one a newer decision replaced.
func isActiveDecision(e MemoryEntry) bool {
	return strings.EqualFold(strings.TrimSpace(e.Get("status")), StatusActive) &&
		!e.Flags.Unconfirmed && e.Flags.SupersededBy == ""
}

// indexLine renders one note as a single index line, e.g. "- Login crash ·
// android · auth · 2026-09-14 (3 months ago) · applies to app/auth/ →
// <id>". On a big brain the index fills the whole budget, so a line leaves
// out what the agent can derive: the folder heading above it gives the
// kind of note and, with the id, the file; `verified` only shows next to a
// ⚠, where it explains the warning.
func indexLine(e MemoryEntry, now time.Time) string {
	parts := []string{e.Title}
	if st := strings.TrimSpace(e.Get("status")); st != "" && !strings.EqualFold(st, StatusActive) {
		parts = append(parts, st)
	}
	if e.Flags.Unconfirmed {
		parts = append(parts, "unconfirmed")
	}
	if e.Flags.SupersededBy != "" {
		parts = append(parts, "superseded by "+e.Flags.SupersededBy)
	}
	if e.Flags.ReplacementProposed != "" {
		parts = append(parts, "replacement proposed by "+e.Flags.ReplacementProposed+" (unconfirmed)")
	}
	for _, k := range []string{"platform", "area"} {
		if v := e.Get(k); v != "" {
			parts = append(parts, v)
		}
	}
	if d, err := time.Parse("2006-01-02", e.Get("date")); err == nil {
		parts = append(parts, fmt.Sprintf("%s (%s)", e.Get("date"), relativeAge(d, now)))
	}
	if v := e.Get("verified"); v != "" && len(e.Flags.Warnings) > 0 {
		parts = append(parts, "verified "+v)
	}
	parts = append(parts, e.Flags.Warnings...)
	if at := appliesTo(e); len(at) > 0 {
		parts = append(parts, "applies to "+strings.Join(at, ", "))
	}
	line := "- " + strings.Join(parts, " · ") + " → " + e.Get("id")
	if e.Legacy {
		line += " (still in " + path.Base(e.Path) + ")"
	}
	return line
}

// appliesTo returns where a note applies: the `paths:` globs when set,
// otherwise the folders of its `### Files`, without repeats. A file at the
// repo root stands for itself, not for the whole repository.
func appliesTo(e MemoryEntry) []string {
	if raw := strings.TrimSpace(e.Get("paths")); raw != "" {
		var out []string
		for _, g := range strings.Split(raw, ",") {
			if g = strings.TrimSpace(g); g != "" {
				out = append(out, g)
			}
		}
		return out
	}
	seen := map[string]bool{}
	var out []string
	for _, f := range e.Files {
		f = path.Clean(strings.TrimPrefix(filepath.ToSlash(strings.TrimSpace(f)), "./"))
		item := f
		if dir := path.Dir(f); dir != "." {
			item = dir + "/"
		}
		if !seen[item] {
			seen[item] = true
			out = append(out, item)
		}
	}
	return out
}

// relativeAge renders how long ago d was, in whole days, months (30 days)
// or years (365 days).
func relativeAge(d, now time.Time) string {
	days := int(truncateToDay(now).Sub(truncateToDay(d)).Hours() / 24)
	plural := func(n int, unit string) string {
		if n == 1 {
			return "1 " + unit + " ago"
		}
		return fmt.Sprintf("%d %ss ago", n, unit)
	}
	switch {
	case days <= 0:
		return "today"
	case days < 30:
		return plural(days, "day")
	case days < 365:
		return plural(days/30, "month")
	default:
		return plural(days/365, "year")
	}
}

// NoteView is one note as `show` / `mobile_get` return it.
type NoteView struct {
	ID       string `json:"id"`
	Section  string `json:"section"`
	Path     string `json:"path"` // relative to the project root
	Markdown string `json:"markdown"`
}

// ShowNote returns the full text of the note with the given id: the card
// verbatim, or, for a note still only in an old single-file memory, the
// card it would become.
func ShowNote(p BrainPaths, id string) (NoteView, error) {
	id = strings.TrimSpace(id)
	notes, err := LoadNotes(p)
	if err != nil {
		return NoteView{}, err
	}
	for _, n := range notes {
		if n.Get("id") != id {
			continue
		}
		v := NoteView{ID: id, Section: n.Section, Path: n.Path, Markdown: renderMigratedCard(n)}
		if !n.Legacy {
			data, err := os.ReadFile(filepath.Join(p.Root, filepath.FromSlash(n.Path)))
			if err != nil {
				return NoteView{}, fmt.Errorf("read %s: %w", n.Path, err)
			}
			v.Markdown = normalizeNewlines(string(data))
		}
		return v, nil
	}
	return NoteView{}, fmt.Errorf("no entry with id %q found in the brain", id)
}
