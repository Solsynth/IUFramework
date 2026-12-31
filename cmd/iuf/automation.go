package main

import (
	"fmt"
	"os"

	"src.solsynth.dev/islandui/iuf/internal/automationcli"
)

// runAutomation runs `iuf automation`: the client of plugins/automation's
// socket, whose guide is the embedded automation skill.
func runAutomation(args []string) int {
	skill, err := skillFS.ReadFile("skills/automation/SKILL.md")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	return automationcli.Run(args, os.Stdin, os.Stdout, os.Stderr, automationcli.Options{Skill: skill})
}
