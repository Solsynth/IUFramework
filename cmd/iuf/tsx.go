//go:build !js

package main

import (
	"errors"
	"fmt"
	"io"
	"os"

	"src.solsynth.dev/islandui/iuf/dialect/tsx/bundler"
)

func runTSX(args []string) error {
	fs := newFlags("tsx", "[-o file] [-entry file] [-check] [dir]", `Compiles a TSX app into one JavaScript bundle ahead of time, for package
tsx and its Run, so a release binary embeds the precompiled script and
links neither package bundler nor esbuild. Without -o, the bundle goes to
standard output.

	//go:generate go run ../../cmd/iuf tsx -o app.bundle.js .
	//go:embed app.bundle.js
	var bundle string

	//go:build !js
	view := tsx.Run(bundle)

With -check, iuf tsx compiles and fails when the -o file is not the bundle;
use it in tests to keep a checked-in bundle up to date.`)
	out := fs.String("o", "", "write the bundle to this file (default stdout); relative to the current directory")
	entry := fs.String("entry", "App.tsx", "entry module, relative to dir")
	check := fs.Bool("check", false, "compile and fail when the -o file is not the bundle")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if fs.NArg() > 1 {
		return fmt.Errorf("tsx accepts one app directory")
	}
	dir := "."
	if fs.NArg() == 1 {
		dir = fs.Arg(0)
	}
	if *check && *out == "" {
		return errors.New("-check needs -o")
	}
	fi, err := os.Stat(dir)
	if err != nil {
		return err
	}
	if !fi.IsDir() {
		return fmt.Errorf("%s is not a directory", dir)
	}
	bundle, err := bundler.Compile(os.DirFS(dir), *entry)
	if err != nil {
		return err
	}
	if *check {
		have, err := os.ReadFile(*out)
		if err != nil {
			return fmt.Errorf("check %s: %w", *out, err)
		}
		if string(have) != bundle {
			return fmt.Errorf("%s is out of date; regenerate it with `iuf tsx` or `go generate`", *out)
		}
		return nil
	}
	if *out == "" {
		_, err := io.WriteString(os.Stdout, bundle)
		return err
	}
	if err := os.WriteFile(*out, []byte(bundle), 0o644); err != nil {
		return err
	}
	return nil
}
