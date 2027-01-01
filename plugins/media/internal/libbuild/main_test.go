package main

import "testing"

func TestSelectTargetsMobileKeys(t *testing.T) {
	got, err := selectTargets("ios-arm64,ios-simulator-arm64,android-arm64,android-amd64")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"ios-arm64", "ios-simulator-arm64", "android-arm64", "android-amd64"}
	if len(got) != len(want) {
		t.Fatalf("targets = %v, want %v", got, want)
	}
	for i, id := range want {
		if got[i].id() != id {
			t.Errorf("target %d = %q, want %q", i, got[i].id(), id)
		}
	}
}

func TestSelectTargetsAllIncludesMobile(t *testing.T) {
	all, err := selectTargets("all")
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"ios-arm64", "ios-simulator-arm64", "android-arm64", "android-amd64"} {
		found := false
		for _, target := range all {
			if target.id() == id {
				found = true
				break
			}
		}
		if !found {
			t.Errorf("all targets lack %s", id)
		}
	}
}
