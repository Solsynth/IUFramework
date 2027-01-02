// Command iuf is the IUF development tool: it scaffolds projects,
// generates the typed TypeScript client for bound Go services, runs apps in
// development and builds packaged production apps.
package main

import (
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"
	"syscall"
)

const usage = `iuf is the tool for IUF desktop applications.

Usage:

	iuf <command> [arguments]

Commands:

	init [dir]           create a new project (Go + TypeScript frontend built with Vite)
	skills [get <name>]  list the guides for agents, or print one
	install-skills [dir] install or update the iuf-skills agent skill
	vet [dir]            run Go vet and check the native UI
	migrate-ui [dir]     rewrite native UI of before 1.0 toward 1.0 (-write to apply)
	automation <command> drive a running app through the automation plugin (iuf automation help)
	generate             write the typed TypeScript client for bound Go services,
	                     and the accessors of the app's catalogs of messages
	licenses [dir]       collect open-source license texts into a JSON file
	tsx                  compile a TSX app to one JavaScript bundle ahead of time
	i18n check [dir]     check the app's catalogs of messages
	dev                  run a development build with live reload
	clean                remove build caches (native modules and media)
	build                build production apps (a .app and a .dmg on macOS)
	native <command>     make, check, call and build native modules in Swift,
	                     Kotlin, Rust or Zig, experimental (iuf native help)
	keygen               create the key pair that signs updates
	devices              list the simulators, emulators and devices iuf dev -device takes
	publish              upload a build to the App Store, Google Play or Solsynth Express
	doctor               check that the development environment is ready
	version              print the IUF version

Run "iuf <command> -h" for the flags of a command.
`

const version = "1.0.0-beta.19"

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	cmd, args := os.Args[1], os.Args[2:]
	running = cmd
	if cmd == "gen" {
		running = "generate"
	}
	// Ctrl+C leaves the line of a step in progress, not its spinner. iuf dev
	// stops its app first.
	if cmd == "build" || cmd == "native" || cmd == "generate" || cmd == "gen" || cmd == "init" || cmd == "publish" {
		go func() {
			sig := make(chan os.Signal, 1)
			signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
			<-sig
			con.interrupted()
			os.Exit(130)
		}()
	}
	var err error
	switch cmd {
	case "init":
		err = runInit(args)
	case "skills":
		err = runSkills(args)
	case "install-skills":
		err = runInstallSkills(args)
	case "vet":
		err = runVet(args)
	case "migrate-ui":
		err = runMigrateUI(args)
	case "automation":
		if code := runAutomation(args); code != 0 {
			os.Exit(code)
		}
	case "generate", "gen":
		err = runGenerate(args)
	case "licenses":
		err = runLicenses(args)
	case "tsx":
		err = runTSX(args)
	case "dev":
		err = runDev(args)
	case "clean":
		err = runClean(args)
	case "i18n":
		err = runI18n(args)
	case "build":
		err = runBuild(args)
	case "native":
		err = runNative(args)
	case "doctor":
		err = runDoctor(args)
	case "devices":
		err = runDevices(args)
	case "publish":
		err = runPublish(args)
	case "keygen":
		err = runKeygen(args)
	case "sign-uninstaller": // run by makensis, see uninstallerSigning
		err = runSignUninstaller(args)
	case "version", "-v", "--version":
		fmt.Println("iuf", version)
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "iuf: unknown command %q\n\n%s", cmd, usage)
		os.Exit(2)
	}
	if err != nil {
		if !errors.Is(err, flag.ErrHelp) {
			con.fatal(err)
		}
		os.Exit(1)
	}
}

// newFlags creates a flag set that prints a usage line for a command.
func newFlags(name, args, summary string) *flag.FlagSet {
	fs := flag.NewFlagSet(name, flag.ContinueOnError)
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: iuf %s %s\n\n%s\n\nFlags:\n", name, args, summary)
		fs.PrintDefaults()
	}
	return fs
}

func splitList(s string) []string {
	var out []string
	for p := range strings.SplitSeq(s, ",") {
		if p = strings.TrimSpace(p); p != "" {
			out = append(out, p)
		}
	}
	return out
}
