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

const (
	// iconsImportPath is the package of the Material Symbols fonts and their
	// codepoints. A production build shakes the fonts down to the glyphs the
	// app's sources reference.
	iconsImportPath = "src.solsynth.dev/islandui/iuf/icons"
	// iuiImportPath is IslandUI, whose icon variables wrap the codepoints.
	iuiImportPath = "src.solsynth.dev/islandui/iuf/blueprints/iui"
)

// iconShapes are the shape parts of Material Symbols' font files:
// MaterialSymbolsOutlined.ttf, MaterialSymbolsRoundedFilled.ttf and so on.
var iconShapes = [...]string{"Outlined", "Rounded", "Sharp"}

// iconFontFile returns the file name of the Material Symbols font of shape
// and fill.
func iconFontFile(shape string, filled bool) string {
	if filled {
		return "MaterialSymbols" + shape + "Filled.ttf"
	}
	return "MaterialSymbols" + shape + ".ttf"
}

// hasIconFonts reports whether dir is the icons package, with all six
// Material Symbols fonts.
func hasIconFonts(dir string) bool {
	for _, shape := range iconShapes {
		for _, filled := range [...]bool{false, true} {
			if !fileExists(filepath.Join(dir, "material", iconFontFile(shape, filled))) {
				return false
			}
		}
	}
	return true
}

// iconFontOverlay adds to overlay the shaken copies of the six Material
// Symbols fonts that the app's targets build from package icons: the glyphs
// its sources reference through blueprints/iui's icon variables or through
// the icons package's constants directly. It does nothing when the app does
// not use package icons.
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
	var iconsDir string
	for _, dir := range dirs {
		if hasIconFonts(dir) {
			iconsDir = dir
			break
		}
	}
	if iconsDir == "" {
		return nil
	}
	iuiDir := packageDirNamed(dirs, "iui")

	consts, err := readIconConstants(iconsDir)
	if err != nil {
		return err
	}
	defs := map[string]iconDef{}
	if iuiDir != "" {
		defs, err = readIconDefs(iuiDir, consts)
		if err != nil {
			return err
		}
	}
	used, direct, err := usedIcons(dirs, iuiDir, defs, consts)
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
	for name := range direct {
		// Which family a direct codepoint is drawn in is not known here, so
		// every shape of both fills holds the glyph.
		cp := consts[name]
		outlined = append(outlined, cp)
		filled = append(filled, cp)
	}
	if len(outlined) == 0 && len(filled) == 0 {
		return nil
	}
	slices.Sort(outlined)
	outlined = slices.Compact(outlined)
	slices.Sort(filled)
	filled = slices.Compact(filled)

	fontDir := filepath.Join(work, "iconfonts")
	if err := os.MkdirAll(fontDir, 0o755); err != nil {
		return err
	}
	fills := [...]struct {
		filled bool
		cps    []rune
	}{{false, outlined}, {true, filled}}
	for _, shape := range iconShapes {
		for _, f := range fills {
			name := iconFontFile(shape, f.filled)
			source := filepath.Join(iconsDir, "material", name)
			data, err := os.ReadFile(source)
			if err != nil {
				return err
			}
			shaken, err := fontsubset.TTF(data, f.cps)
			if err != nil {
				return fmt.Errorf("%s: %w", source, err)
			}
			out := filepath.Join(fontDir, name)
			if err := os.WriteFile(out, shaken, 0o644); err != nil {
				return err
			}
			overlay[source] = out
		}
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

// packageDirNamed returns the directory of the package of dirs with the
// given name, if any is among them.
func packageDirNamed(dirs []string, name string) string {
	fset := token.NewFileSet()
	for _, dir := range dirs {
		entries, err := os.ReadDir(dir)
		if err != nil {
			continue
		}
		for _, e := range entries {
			n := e.Name()
			if e.IsDir() || !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
				continue
			}
			f, err := parser.ParseFile(fset, filepath.Join(dir, n), nil, parser.PackageClauseOnly)
			if err == nil && f.Name.Name == name {
				return dir
			}
		}
	}
	return ""
}

type iconDef struct {
	glyph  rune
	filled bool
}

// readIconConstants reads the integer constants of package icons: the
// Material… codepoints that the generated file names.
func readIconConstants(dir string) (map[string]rune, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	consts := map[string]rune{}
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
			if !ok || gd.Tok != token.CONST {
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
					lit, ok := vs.Values[i].(*ast.BasicLit)
					if !ok || lit.Kind != token.INT {
						continue
					}
					v, err := strconv.ParseUint(lit.Value, 0, 32)
					if err != nil {
						continue
					}
					consts[id.Name] = rune(v)
				}
			}
		}
	}
	if len(consts) == 0 {
		return nil, fmt.Errorf("%s: no icon codepoints", dir)
	}
	return consts, nil
}

// readIconDefs reads the Icon vars of the iui package and the glyphs they
// draw.
func readIconDefs(dir string, consts map[string]rune) (map[string]iconDef, error) {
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
		aliases, dot := importAliases(f, iconsImportPath)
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
					if !ok || fun.Name != "materialIcon" && fun.Name != "materialFilledIcon" {
						continue
					}
					constName, ok := iconConstName(call.Args[0], aliases, dot)
					if !ok {
						return nil, fmt.Errorf("iui: %s: %s is not an icons constant", id.Name, exprName(call.Args[0]))
					}
					cp, ok := consts[constName]
					if !ok {
						return nil, fmt.Errorf("iui: %s: icons.%s is not a codepoint", id.Name, constName)
					}
					defs[id.Name] = iconDef{glyph: cp, filled: fun.Name == "materialFilledIcon"}
				}
			}
		}
	}
	return defs, nil
}

// importAliases returns the local names under which f imports path, and
// whether it dot-imports it.
func importAliases(f *ast.File, path string) (aliases map[string]bool, dot bool) {
	for _, imp := range f.Imports {
		p, err := strconv.Unquote(imp.Path.Value)
		if err != nil || p != path {
			continue
		}
		if imp.Name == nil {
			if aliases == nil {
				aliases = map[string]bool{}
			}
			aliases[filepath.Base(path)] = true
			continue
		}
		switch imp.Name.Name {
		case "_":
		case ".":
			dot = true
		default:
			if aliases == nil {
				aliases = map[string]bool{}
			}
			aliases[imp.Name.Name] = true
		}
	}
	return aliases, dot
}

func iconConstName(n ast.Node, aliases map[string]bool, dot bool) (string, bool) {
	switch x := n.(type) {
	case *ast.SelectorExpr:
		if id, ok := x.X.(*ast.Ident); ok && aliases[id.Name] {
			return x.Sel.Name, true
		}
	case *ast.Ident:
		if dot {
			return x.Name, true
		}
	}
	return "", false
}

func exprName(expr ast.Expr) string {
	switch x := expr.(type) {
	case *ast.SelectorExpr:
		return exprName(x.X) + "." + x.Sel.Name
	case *ast.Ident:
		return x.Name
	}
	return fmt.Sprintf("%T", expr)
}

// usedIcons returns the iui icon variables that dirs reference (through
// iui's own components or as an imported package) and the icons constants
// that packages other than iui reference directly.
func usedIcons(dirs []string, iuiDir string, defs map[string]iconDef, consts map[string]rune) (used map[string]bool, direct map[string]bool, err error) {
	used = map[string]bool{}
	direct = map[string]bool{}
	fset := token.NewFileSet()
	for _, dir := range dirs {
		own := iuiDir != "" && filepath.Clean(dir) == filepath.Clean(iuiDir)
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
				return nil, nil, err
			}
			if !own && !bytes.Contains(data, []byte(iuiImportPath)) && !bytes.Contains(data, []byte(iconsImportPath)) {
				continue
			}
			f, err := parser.ParseFile(fset, filepath.Join(dir, name), data, 0)
			if err != nil {
				return nil, nil, err
			}
			if own {
				collectOwnIcons(f, defs, used)
				continue
			}
			if aliases, dot := importAliases(f, iuiImportPath); len(aliases) > 0 || dot {
				collectSelectors(f, aliases, dot, defs, used)
			}
			if aliases, dot := importAliases(f, iconsImportPath); len(aliases) > 0 || dot {
				collectConstantSelectors(f, aliases, dot, consts, direct)
			}
		}
	}
	return used, direct, nil
}

// collectOwnIcons marks the iui icon variables that the iui package's own
// components reference.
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

// collectSelectors marks the iui icon variables that f selects from the iui
// package.
func collectSelectors(f *ast.File, aliases map[string]bool, dot bool, defs map[string]iconDef, used map[string]bool) {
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

// collectConstantSelectors marks the icons constants that f names.
func collectConstantSelectors(f *ast.File, aliases map[string]bool, dot bool, consts map[string]rune, used map[string]bool) {
	if len(aliases) == 0 && !dot {
		return
	}
	ast.Inspect(f, func(n ast.Node) bool {
		name, ok := iconConstName(n, aliases, dot)
		if !ok {
			return true
		}
		if _, ok := consts[name]; ok {
			used[name] = true
		}
		return true
	})
}
