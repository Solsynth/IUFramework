package main

import (
	"fmt"
	"os"
	"path/filepath"
)

// runClean removes build caches: the repository's .iuf/native cache and the
// user-level native/media build caches (e.g. FFmpeg).
func runClean(args []string) error {
	fs := newFlags("clean", "[dir]", "remove build caches (native modules and media)")
	dir := fs.String("dir", ".", "project directory")
	if err := fs.Parse(args); err != nil {
		return err
	}
	root, err := filepath.Abs(*dir)
	if err != nil {
		return err
	}
	paths := []string{
		filepath.Join(root, ".iuf"),
	}
	if home, err := os.UserHomeDir(); err == nil {
		paths = append(paths,
			filepath.Join(home, ".iuf"),
			filepath.Join(home, "AppData", "Local", "iuf"),
		)
	}
	for _, p := range paths {
		if _, err := os.Stat(p); err != nil {
			continue
		}
		fmt.Printf("removing %s\n", p)
		if err := os.RemoveAll(p); err != nil {
			return fmt.Errorf("remove %s: %w", p, err)
		}
	}
	fmt.Println("clean done")
	return nil
}