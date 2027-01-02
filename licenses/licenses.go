// Package licenses collects and serves open-source license notices for an
// IUF application.
//
// At runtime, [BuildInfo] reads the Go modules compiled into the binary from
// runtime/debug.ReadBuildInfo, and [Register] / [RegisterJSON] let an app add
// full license texts, SPDX identifiers, bundled font or icon notices, and
// asset credits generated ahead of time with `iuf licenses`.
//
// This package uses only the Go standard library and works on desktop,
// mobile, and WebAssembly targets without cgo.
package licenses

import (
	"encoding/json"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
)

// Entry describes one open-source dependency or bundled asset notice.
type Entry struct {
	Name    string `json:"name"`
	Version string `json:"version,omitempty"`
	License string `json:"license,omitempty"`
	Text    string `json:"text,omitempty"`
	URL     string `json:"url,omitempty"`
}

var (
	mu         sync.RWMutex
	registered []Entry
)

// Register adds or updates license entries in the process registry. Entries
// with the same Name are merged into existing entries (non-empty fields
// replace earlier values). It is safe for concurrent use.
func Register(entries ...Entry) {
	mu.Lock()
	defer mu.Unlock()
	for _, e := range entries {
		name := strings.TrimSpace(e.Name)
		if name == "" {
			continue
		}
		e.Name = name
		e.Version = strings.TrimSpace(e.Version)
		e.License = strings.TrimSpace(e.License)
		e.URL = strings.TrimSpace(e.URL)
		if idx := slices.IndexFunc(registered, func(cur Entry) bool {
			return cur.Name == e.Name
		}); idx >= 0 {
			registered[idx] = mergeEntry(registered[idx], e)
		} else {
			registered = append(registered, e)
		}
	}
}

// ParseJSON decodes a JSON array of [Entry] values.
func ParseJSON(data []byte) ([]Entry, error) {
	var entries []Entry
	if err := json.Unmarshal(data, &entries); err != nil {
		return nil, err
	}
	return entries, nil
}

// RegisterJSON parses a JSON array of [Entry] values and passes them to
// [Register].
func RegisterJSON(data []byte) error {
	entries, err := ParseJSON(data)
	if err != nil {
		return err
	}
	Register(entries...)
	return nil
}

// BuildInfo returns entries for every Go module dependency recorded in the
// binary's build information. It returns nil if build info is unavailable.
func BuildInfo() []Entry {
	bi, ok := debug.ReadBuildInfo()
	if !ok || bi == nil {
		return nil
	}
	out := make([]Entry, 0, len(bi.Deps))
	for _, dep := range bi.Deps {
		if dep == nil {
			continue
		}
		mod := dep
		if dep.Replace != nil {
			mod = dep.Replace
		}
		path := strings.TrimSpace(mod.Path)
		if path == "" {
			continue
		}
		ver := strings.TrimSpace(mod.Version)
		if ver == "(devel)" {
			ver = ""
		}
		// Keep the canonical module path when a local directory replacement is used.
		name := strings.TrimSpace(dep.Path)
		if name == "" {
			name = path
		}
		out = append(out, Entry{
			Name:    name,
			Version: ver,
			URL:     ModuleURL(name),
		})
	}
	return sortEntries(out)
}

// All returns the merged list of [BuildInfo] dependencies and entries added
// through [Register] or [RegisterJSON], deduplicated by Name and sorted
// case-insensitively by Name.
//
// When a registered entry matches a build-info module by Name, non-empty
// fields from the registered entry override or enrich the build-info entry.
func All() []Entry {
	return mergeLists(BuildInfo(), snapshotRegistered())
}

// Search returns entries whose Name, Version, or License contains query
// (case-insensitive). An empty or whitespace-only query returns a copy of
// entries.
func Search(entries []Entry, query string) []Entry {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		out := make([]Entry, len(entries))
		copy(out, entries)
		return out
	}
	out := make([]Entry, 0, len(entries))
	for _, e := range entries {
		if strings.Contains(strings.ToLower(e.Name), q) ||
			strings.Contains(strings.ToLower(e.Version), q) ||
			strings.Contains(strings.ToLower(e.License), q) {
			out = append(out, e)
		}
	}
	return out
}

// DetectLicense identifies common open-source licenses from their text and
// returns an SPDX identifier, or an empty string if unrecognized.
func DetectLicense(text string) string {
	// Prefer an explicit SPDX header when present.
	for line := range strings.SplitSeq(text, "\n") {
		trimmed := strings.TrimSpace(line)
		if idx := strings.Index(strings.ToLower(trimmed), "spdx-license-identifier:"); idx >= 0 {
			if id := strings.TrimSpace(trimmed[idx+len("spdx-license-identifier:"):]); id != "" {
				return id
			}
		}
	}
	norm := strings.ToLower(text)
	// Collapse line breaks/extra spaces so wrapped license preambles match reliably.
	collapsed := strings.Join(strings.Fields(norm), " ")
	switch {
	case strings.Contains(collapsed, "gnu affero general public license") && strings.Contains(collapsed, "version 3"):
		return "AGPL-3.0"
	case strings.Contains(collapsed, "gnu lesser general public license") && strings.Contains(collapsed, "version 3"):
		return "LGPL-3.0"
	case strings.Contains(collapsed, "gnu lesser general public license") && strings.Contains(collapsed, "version 2.1"):
		return "LGPL-2.1"
	case strings.Contains(collapsed, "gnu general public license") && strings.Contains(collapsed, "version 3"):
		return "GPL-3.0"
	case strings.Contains(collapsed, "gnu general public license") && strings.Contains(collapsed, "version 2"):
		return "GPL-2.0"
	case strings.Contains(collapsed, "apache license") && strings.Contains(collapsed, "version 2.0"):
		return "Apache-2.0"
	case strings.Contains(collapsed, "mozilla public license") && strings.Contains(collapsed, "2.0"):
		return "MPL-2.0"
	case strings.Contains(collapsed, "sil open font license") && strings.Contains(collapsed, "1.1"):
		return "OFL-1.1"
	case strings.Contains(collapsed, "permission is hereby granted, free of charge, to any person obtaining a copy"):
		return "MIT"
	case strings.Contains(collapsed, "permission to use, copy, modify, and/or distribute this software for any purpose with or without fee"),
		strings.Contains(collapsed, "permission to use, copy, modify, and distribute this software for any purpose with or without fee"):
		return "ISC"
	case strings.Contains(collapsed, "this is free and unencumbered software released into the public domain"):
		return "Unlicense"
	case strings.Contains(collapsed, "cc0 1.0 universal"):
		return "CC0-1.0"
	case strings.Contains(collapsed, "redistribution and use in source and binary forms"):
		if strings.Contains(collapsed, "neither the name of") || strings.Contains(collapsed, "names of its contributors") || strings.Contains(collapsed, "the name of the copyright holder") || strings.Contains(collapsed, "endorse or promote") {
			return "BSD-3-Clause"
		}
		return "BSD-2-Clause"
	case strings.Contains(collapsed, "boost software license"):
		return "BSL-1.0"
	case strings.Contains(collapsed, "zlib") && strings.Contains(collapsed, "altered source versions must be plainly marked"):
		return "Zlib"
	default:
		return ""
	}
}

// ModuleURL derives a repository or package URL for common Go module paths.
// It returns an empty string when the path does not map to a known host.
func ModuleURL(path string) string {
	path = strings.TrimSpace(path)
	if path == "" || strings.ContainsAny(path, " \t\r\n") {
		return ""
	}
	parts := strings.Split(path, "/")
	switch parts[0] {
	case "github.com", "gitlab.com", "codeberg.org", "bitbucket.org":
		if len(parts) >= 3 {
			return "https://" + strings.Join(parts[:3], "/")
		}
	case "golang.org":
		if len(parts) >= 3 && parts[1] == "x" {
			return "https://pkg.go.dev/" + path
		}
	case "gopkg.in":
		if len(parts) >= 2 {
			return "https://pkg.go.dev/" + path
		}
	}
	if strings.Contains(parts[0], ".") && len(parts) >= 2 {
		return "https://" + path
	}
	return ""
}

func snapshotRegistered() []Entry {
	mu.RLock()
	defer mu.RUnlock()
	out := make([]Entry, len(registered))
	copy(out, registered)
	return out
}

func mergeLists(base, overlay []Entry) []Entry {
	byName := make(map[string]Entry, len(base)+len(overlay))
	for _, e := range base {
		if e.Name == "" {
			continue
		}
		byName[e.Name] = e
	}
	for _, e := range overlay {
		if e.Name == "" {
			continue
		}
		if cur, ok := byName[e.Name]; ok {
			byName[e.Name] = mergeEntry(cur, e)
		} else {
			byName[e.Name] = e
		}
	}
	out := make([]Entry, 0, len(byName))
	for _, e := range byName {
		out = append(out, e)
	}
	return sortEntries(out)
}

func mergeEntry(base, over Entry) Entry {
	out := base
	if over.Version != "" {
		out.Version = over.Version
	}
	if over.License != "" {
		out.License = over.License
	}
	if over.Text != "" {
		out.Text = over.Text
	}
	if over.URL != "" {
		out.URL = over.URL
	}
	return out
}

func sortEntries(entries []Entry) []Entry {
	slices.SortFunc(entries, func(a, b Entry) int {
		if c := strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)); c != 0 {
			return c
		}
		return strings.Compare(a.Version, b.Version)
	})
	return entries
}

func reset() {
	mu.Lock()
	defer mu.Unlock()
	registered = nil
}
