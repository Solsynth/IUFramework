package licenses

import (
	"testing"
)

func TestRegisterAndMerge(t *testing.T) {
	reset()
	t.Cleanup(reset)

	Register(Entry{Name: "example.com/b", Version: "v1.0.0", License: "MIT"})
	Register(Entry{Name: "example.com/a", Version: "v2.0.0"})
	Register(Entry{Name: "example.com/a", License: "Apache-2.0", Text: "Apache License Version 2.0"})

	got := mergeLists(
		[]Entry{
			{Name: "example.com/a", Version: "v2.1.0", URL: "https://example.com/a"},
			{Name: "example.com/c", Version: "v0.1.0"},
		},
		snapshotRegistered(),
	)
	if len(got) != 3 {
		t.Fatalf("len = %d, want 3", len(got))
	}
	if got[0].Name != "example.com/a" || got[0].Version != "v2.0.0" || got[0].License != "Apache-2.0" || got[0].URL != "https://example.com/a" {
		t.Fatalf("entry 0 = %+v", got[0])
	}
	if got[1].Name != "example.com/b" || got[1].License != "MIT" {
		t.Fatalf("entry 1 = %+v", got[1])
	}
	if got[2].Name != "example.com/c" {
		t.Fatalf("entry 2 = %+v", got[2])
	}
}

func TestRegisterJSON(t *testing.T) {
	reset()
	t.Cleanup(reset)

	raw := `[{"name":"Nunito","license":"OFL-1.1","text":"SIL Open Font License 1.1"}]`
	if err := RegisterJSON([]byte(raw)); err != nil {
		t.Fatalf("RegisterJSON: %v", err)
	}
	all := All()
	var found bool
	for _, e := range all {
		if e.Name == "Nunito" && e.License == "OFL-1.1" {
			found = true
		}
	}
	if !found {
		t.Fatalf("Nunito entry not found in All(): %+v", all)
	}
	if err := RegisterJSON([]byte(`not json`)); err == nil {
		t.Fatal("expected error for invalid JSON")
	}
}

func TestSearch(t *testing.T) {
	entries := []Entry{
		{Name: "github.com/coder/websocket", Version: "v1.8.17", License: "ISC"},
		{Name: "golang.org/x/image", Version: "v0.46.0", License: "BSD-3-Clause"},
		{Name: "Nunito", License: "OFL-1.1"},
	}
	if got := Search(entries, ""); len(got) != 3 {
		t.Fatalf("empty query len = %d, want 3", len(got))
	}
	if got := Search(entries, "bsd"); len(got) != 1 || got[0].Name != "golang.org/x/image" {
		t.Fatalf("bsd query = %+v", got)
	}
	if got := Search(entries, "1.8"); len(got) != 1 || got[0].Name != "github.com/coder/websocket" {
		t.Fatalf("version query = %+v", got)
	}
	if got := Search(entries, "nunito"); len(got) != 1 || got[0].Name != "Nunito" {
		t.Fatalf("name query = %+v", got)
	}
}

func TestDetectLicense(t *testing.T) {
	cases := []struct {
		text string
		want string
	}{
		{"GNU AFFERO GENERAL PUBLIC LICENSE\nVersion 3, 19 November 2007", "AGPL-3.0"},
		{"GNU LESSER GENERAL PUBLIC LICENSE\nVersion 3", "LGPL-3.0"},
		{"GNU GENERAL PUBLIC LICENSE\nVersion 3", "GPL-3.0"},
		{"Apache License\nVersion 2.0, January 2004", "Apache-2.0"},
		{"Mozilla Public License Version 2.0", "MPL-2.0"},
		{"SIL Open Font License, Version 1.1", "OFL-1.1"},
		{"Permission is hereby granted, free of charge, to any person obtaining a copy of this software", "MIT"},
		{"Permission to use, copy, modify, and/or distribute this software for any purpose with or without fee", "ISC"},
		{"Permission to use, copy, modify, and distribute this software for any\npurpose with or without fee is hereby granted", "ISC"},
		{"SPDX-License-Identifier: Unlicense OR BSD-3-Clause\n\nBoth licenses are reproduced below.", "Unlicense OR BSD-3-Clause"},
		{"This is free and unencumbered software released into the public domain.", "Unlicense"},
		{"Redistribution and use in source and binary forms, with or without modification... Neither the name of the author", "BSD-3-Clause"},
		{"Redistribution and use in source and binary forms, with or without modification, are permitted.", "BSD-2-Clause"},
		{"Boost Software License - Version 1.0", "BSL-1.0"},
		{"zlib license: Altered source versions must be plainly marked as such", "Zlib"},
		{"custom proprietary text", ""},
	}
	for _, tc := range cases {
		if got := DetectLicense(tc.text); got != tc.want {
			t.Errorf("DetectLicense(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestModuleURL(t *testing.T) {
	cases := []struct {
		path string
		want string
	}{
		{"github.com/coder/websocket", "https://github.com/coder/websocket"},
		{"github.com/owner/repo/v2", "https://github.com/owner/repo"},
		{"golang.org/x/image", "https://pkg.go.dev/golang.org/x/image"},
		{"gopkg.in/yaml.v3", "https://pkg.go.dev/gopkg.in/yaml.v3"},
		{"src.solsynth.dev/islandui/iuf", "https://src.solsynth.dev/islandui/iuf"},
		{"Nunito", ""},
		{"", ""},
	}
	for _, tc := range cases {
		if got := ModuleURL(tc.path); got != tc.want {
			t.Errorf("ModuleURL(%q) = %q, want %q", tc.path, got, tc.want)
		}
	}
}
