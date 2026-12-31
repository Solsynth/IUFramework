package main

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"src.solsynth.dev/islandui/iuf/internal/fontsubset"
)

// iconImportPath is IslandUI's icon package. Its material fonts hold every
// Material Symbols glyph; a production build shakes them down to the icons
// the app's sources reference.
const iconImportPath = "src.solsynth.dev/islandui/iuf/blueprints/iui"

// iconFontOverlay adds to overlay the shaken copies of the icon fonts for
// the blueprints/iui package the app's targets build from. It does nothing
// when the app does not use IslandUI.
func iconFontOverlay(c *Config, targets []string, work string, overlay map[string]string) error {
	var dirs []string
	seenTarget := map[string]bool{}
	for _, t := range targets {
		goos, goarch := targetPlatform(t)
		key := goos + "/" + goarch
		if seenTarget[key] {
			continue
		}
		seenTarget[key] = true
		found, err := c.packageDirs(goos, goarch)
		if err != nil {
			return fmt.Errorf("icon fonts: %w", err)
		}
		for _, dir := range found {
			if !slices.Contains(dirs, dir) {
				dirs = append(dirs, dir)
			}
		}
	}
	var iuiDir string
	for _, dir := range dirs {
		if fileExists(filepath.Join(dir, "icons.go")) && fileExists(filepath.Join(dir, "material", "MaterialSymbolsOutlined.ttf")) {
			iuiDir = dir
			break
		}
	}
	if iuiDir == "" {
		return nil
	}

	defs, err := readIconDefs(iuiDir)
	if err != nil {
		return err
	}
	used, err := usedIconVars(dirs, iuiDir, defs)
	if err != nil {
		return err
	}
	var outlined, filled []rune
	for name := range used {
		def := defs[name]
		if def.filled {
			filled = append(filled, def.glyph)
		} else {
			outlined = append(outlined, def.glyph)
		}
	}
	slices.Sort(outlined)
	outlined = slices.Compact(outlined)
	slices.Sort(filled)
	filled = slices.Compact(filled)

	fontDir := filepath.Join(work, "iconfonts")
	if err := os.MkdirAll(fontDir, 0o755); err != nil {
		return err
	}
	for _, f := range []struct {
		name string
		cps  []rune
	}{
		{"MaterialSymbolsOutlined.ttf", outlined},
		{"MaterialSymbolsOutlinedFilled.ttf", filled},
	} {
		source := filepath.Join(iuiDir, "material", f.name)
		data, err := os.ReadFile(source)
		if err != nil {
			return err
		}
		shaken, err := fontsubset.TTF(data, f.cps)
		if err != nil {
			return fmt.Errorf("%s: %w", source, err)
		}
		out := filepath.Join(fontDir, f.name)
		if err := os.WriteFile(out, shaken, 0o644); err != nil {
			return err
		}
		overlay[source] = out
	}
	return nil
}

// targetPlatform is the GOOS/GOARCH whose packages a build target has.
func targetPlatform(t string) (goos, goarch string) {
	switch {
	case isWebPlatform(t):
		return "js", "wasm"
	case t == "ios" || t == "ios/arm64" || t == "ios/simulator":
		return "ios", "arm64"
	case t == "android" || strings.HasPrefix(t, "android/"):
		_, arch, _ := strings.Cut(t, "/")
		if arch == "" {
			arch = "arm64"
		}
		return "android", arch
	default:
		goos, goarch, _ := strings.Cut(t, "/")
		return goos, goarch
	}
}

type iconDef struct {
	glyph  rune
	filled bool
}

// readIconDefs reads the Icon vars of the iui package and their glyphs.
func readIconDefs(dir string) (map[string]iconDef, error) {
	codepoints, err := readIconCodepoints(filepath.Join(dir, "material", "codepoints"))
	if err != nil {
		return nil, err
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	defs := map[string]iconDef{}
	fset := token.NewFileSet()
	for _, e := range entries {
		name := e.Name()
		if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(fset, filepath.Join(dir, name), nil, 0)
		if err != nil {
			return nil, err
		}
		for _, decl := range f.Decls {
			gd, ok := decl.(*ast.GenDecl)
			if !ok || gd.Tok != token.VAR {
				continue
			}
			for _, spec := range gd.Specs {
				vs, ok := spec.(*ast.ValueSpec)
				if !ok {
					continue
				}
				for i, id := range vs.Names {
					if i >= len(vs.Values) {
						continue
					}
					call, ok := vs.Values[i].(*ast.CallExpr)
					if !ok || len(call.Args) != 1 {
						continue
					}
					fun, ok := call.Fun.(*ast.Ident)
					if !ok || fun.Name != "materialIcon" {
						continue
					}
					lit, ok := call.Args[0].(*ast.BasicLit)
					if !ok || lit.Kind != token.STRING {
						continue
					}
					iconName, err := strconv.Unquote(lit.Value)
					if err != nil {
						return nil, err
					}
					filled := strings.HasSuffix(iconName, "_fill")
					base := strings.TrimSuffix(iconName, "_fill")
					cp, ok := codepoints[base]
					if !ok {
						return nil, fmt.Errorf("iui: material icon %q: no codepoint", iconName)
					}
					defs[id.Name] = iconDef{glyph: cp, filled: filled}
				}
			}
		}
	}
	return defs, nil
}

func readIconCodepoints(path string) (map[string]rune, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	m := map[string]rune{}
	for line := range strings.SplitSeq(strings.TrimSpace(string(data)), "\n") {
		fields := strings.Fields(line)
		if len(fields) != 2 {
			return nil, fmt.Errorf("%s: malformed line %q", path, line)
		}
		cp, err := strconv.ParseUint(fields[1], 16, 32)
		if err != nil {
			return nil, fmt.Errorf("%s: %q: %w", path, line, err)
		}
		m[fields[0]] = rune(cp)
	}
	return m, nil
}

// usedIconVars returns the Icon vars referenced by dirs, including the iui
// package's own components, whose icons any of them may draw.
func usedIconVars(dirs []string, iuiDir string, defs map[string]iconDef) (map[string]bool, error) {
	used := map[string]bool{}
	fset := token.NewFileSet()
	for _, dir := range dirs {
		own := filepath.Clean(dir) == filepath.Clean(iuiDir)
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			name := e.Name()
			if e.IsDir() || !strings.HasSuffix(name, ".go") || strings.HasSuffix(name, "_test.go") {
				continue
			}
			data, err := os.ReadFile(filepath.Join(dir, name))
			if err != nil {
				return nil, err
			}
			if !own && !bytes.Contains(data, []byte("blueprints/iui")) {
				continue
			}
			f, err := parser.ParseFile(fset, filepath.Join(dir, name), data, 0)
			if err != nil {
				return nil, err
			}
			if own {
				collectOwnIcons(f, defs, used)
			} else {
				collectImportedIcons(f, defs, used)
			}
		}
	}
	return used, nil
}

func collectOwnIcons(f *ast.File, defs map[string]iconDef, used map[string]bool) {
	declared := map[*ast.Ident]bool{}
	ast.Inspect(f, func(n ast.Node) bool {
		if vs, ok := n.(*ast.ValueSpec); ok {
			for _, id := range vs.Names {
				declared[id] = true
			}
		}
		return true
	})
	ast.Inspect(f, func(n ast.Node) bool {
		id, ok := n.(*ast.Ident)
		if !ok || declared[id] {
			return true
		}
		if _, ok := defs[id.Name]; ok {
			used[id.Name] = true
		}
		return true
	})
}

func collectImportedIcons(f *ast.File, defs map[string]iconDef, used map[string]bool) {
	aliases := map[string]bool{}
	dot := false
	for _, imp := range f.Imports {
		path, err := strconv.Unquote(imp.Path.Value)
		if err != nil || path != iconImportPath {
			continue
		}
		if imp.Name == nil {
			aliases[filepath.Base(path)] = true
			continue
		}
		switch imp.Name.Name {
		case "_":
		case ".":
			dot = true
		default:
			aliases[imp.Name.Name] = true
		}
	}
	if len(aliases) == 0 && !dot {
		return
	}
	ast.Inspect(f, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.SelectorExpr:
			if id, ok := x.X.(*ast.Ident); ok && aliases[id.Name] {
				if _, ok := defs[x.Sel.Name]; ok {
					used[x.Sel.Name] = true
				}
			}
		case *ast.Ident:
			if dot {
				if _, ok := defs[x.Name]; ok {
					used[x.Name] = true
				}
			}
		}
		return true
	})
}
