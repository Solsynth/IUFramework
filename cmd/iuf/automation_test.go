package main

import (
	"bytes"
	"strings"
	"testing"

	"src.solsynth.dev/islandui/iuf/internal/automationcli"
)

// TestAutomationSkill checks that iuf automation skills prints SKILL.md as
// it is, and that the guide tells of every automation command.
func TestAutomationSkill(t *testing.T) {
	file, err := skillFS.ReadFile("skills/automation/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	var out, errs bytes.Buffer
	if code := automationcli.Run([]string{"skills"}, nil, &out, &errs, automationcli.Options{Skill: file}); code != 0 || errs.Len() > 0 {
		t.Fatalf("skills: exit %d: %s", code, errs.String())
	}
	if !bytes.Equal(out.Bytes(), file) {
		t.Error("iuf automation skills does not print its SKILL.md as it is")
	}
	if !bytes.HasPrefix(file, []byte("---\nname: iuf-automation\ndescription: ")) {
		t.Error("SKILL.md lacks its front matter")
	}
	for _, name := range automationcli.Commands() {
		if !strings.Contains(string(file), "`"+name+" ") && !strings.Contains(string(file), "`"+name+"`") {
			t.Errorf("SKILL.md does not tell of %s", name)
		}
	}
}
