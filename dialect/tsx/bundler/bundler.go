//go:build !js

// Package bundler compiles an IUF TSX app into one JavaScript bundle for
// package tsx. It strips TypeScript and bundles modules with esbuild's Go
// API (no Node is needed) and lowers JSX into calls of the runtime's
// renderer (jsx.go).
package bundler

import (
	"errors"
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/evanw/esbuild/pkg/api"
)

// sources are the extensions an app's import may leave out, in order.
var sources = []string{".tsx", ".ts", ".jsx", ".js", ".mjs"}

// Compile compiles the app whose entry is entry in fsys, and the modules
// it imports, into one script.
func Compile(fsys fs.FS, entry string) (string, error) {
	entry = cleanPath(entry)
	if _, ok := resolve(fsys, entry); !ok {
		return "", fmt.Errorf("cannot find %q", entry)
	}
	result := api.Build(api.BuildOptions{
		EntryPoints: []string{entry},
		Bundle:      true,
		Write:       false,
		Format:      api.FormatIIFE,
		GlobalName:  "__iuf_exports",
		Platform:    api.PlatformNeutral,
		Target:      api.ES2020,
		Supported:   map[string]bool{"dynamic-import": false},
		Outfile:     "bundle.js",
		Charset:     api.CharsetUTF8,
		LogLevel:    api.LogLevelSilent,
		Plugins:     []api.Plugin{appPlugin(fsys)},
	})
	if len(result.Errors) > 0 {
		return "", formatMessages(result.Errors)
	}
	for _, f := range result.OutputFiles {
		if strings.HasSuffix(f.Path, ".js") {
			return string(f.Contents), nil
		}
	}
	return "", errors.New("tsx: esbuild wrote no script")
}

// appPlugin resolves and loads the app's modules from fsys, compiling
// each module's JSX. Bare imports name modules the runtime serves and stay
// require calls.
func appPlugin(fsys fs.FS) api.Plugin {
	return api.Plugin{Name: "iuf-tsx", Setup: func(b api.PluginBuild) {
		b.OnResolve(api.OnResolveOptions{Filter: ".*"}, func(args api.OnResolveArgs) (api.OnResolveResult, error) {
			if isRelative(args.Path) {
				p := path.Join(path.Dir(args.Importer), args.Path)
				if resolved, ok := resolve(fsys, p); ok {
					return api.OnResolveResult{Path: resolved, Namespace: "app"}, nil
				}
				return api.OnResolveResult{}, fmt.Errorf("cannot find %q", args.Path)
			}
			if args.Kind == api.ResolveEntryPoint {
				p := cleanPath(args.Path)
				if resolved, ok := resolve(fsys, p); ok {
					return api.OnResolveResult{Path: resolved, Namespace: "app"}, nil
				}
				return api.OnResolveResult{}, fmt.Errorf("cannot find %q", args.Path)
			}
			if strings.HasPrefix(args.Path, "/") {
				return api.OnResolveResult{}, fmt.Errorf("cannot import %q: import the app's own files by relative paths", args.Path)
			}
			// A bare specifier names a module the runtime serves (iuf).
			return api.OnResolveResult{Path: args.Path, External: true}, nil
		})
		b.OnLoad(api.OnLoadOptions{Filter: ".*", Namespace: "app"}, func(args api.OnLoadArgs) (api.OnLoadResult, error) {
			data, err := fs.ReadFile(fsys, args.Path)
			if err != nil {
				return api.OnLoadResult{}, err
			}
			src := string(data)
			if strings.HasSuffix(args.Path, ".json") {
				return api.OnLoadResult{Contents: &src, Loader: api.LoaderJSON}, nil
			}
			code, err := transform(args.Path, src)
			if err != nil {
				return api.OnLoadResult{}, err
			}
			lowered, err := lower(args.Path, code)
			if err != nil {
				return api.OnLoadResult{}, err
			}
			return api.OnLoadResult{Contents: &lowered, Loader: api.LoaderJS}, nil
		})
	}}
}

// resolve finds the module p names: the file, or it with an extension,
// or its index.
func resolve(fsys fs.FS, p string) (string, bool) {
	if fi, err := fs.Stat(fsys, p); err == nil && !fi.IsDir() {
		return p, true
	}
	for _, ext := range append(append([]string(nil), sources...), ".json") {
		if fi, err := fs.Stat(fsys, p+ext); err == nil && !fi.IsDir() {
			return p + ext, true
		}
	}
	for _, ext := range sources {
		if fi, err := fs.Stat(fsys, path.Join(p, "index"+ext)); err == nil && !fi.IsDir() {
			return path.Join(p, "index"+ext), true
		}
	}
	return "", false
}

// isRelative reports whether an import specifier is relative to the
// importing module.
func isRelative(p string) bool {
	return p == "." || p == ".." || strings.HasPrefix(p, "./") || strings.HasPrefix(p, "../")
}

func cleanPath(p string) string {
	return path.Clean(strings.ReplaceAll(p, "\\", "/"))
}

// transform strips TypeScript and turns JSX into calls of __jsx and
// __frag, as CommonJS with the app's modules left for the outer build to
// bundle.
func transform(file, src string) (string, error) {
	loader := api.LoaderTS
	switch path.Ext(file) {
	case ".tsx":
		loader = api.LoaderTSX
	case ".jsx":
		loader = api.LoaderJSX
	case ".js", ".mjs":
		loader = api.LoaderJS
	}
	r := api.Transform(src, api.TransformOptions{
		Loader:      loader,
		JSX:         api.JSXTransform,
		JSXFactory:  jsxFactory,
		JSXFragment: jsxFragment,
		Format:      api.FormatCommonJS,
		Target:      api.ES2020,
		Sourcefile:  file,
		Charset:     api.CharsetUTF8,
		LogLevel:    api.LogLevelSilent,
	})
	if len(r.Errors) > 0 {
		return "", formatMessages(r.Errors)
	}
	return string(r.Code), nil
}

func formatMessages(msgs []api.Message) error {
	var b strings.Builder
	for i, m := range msgs {
		if i > 0 {
			b.WriteByte('\n')
		}
		if m.Location != nil && m.Location.File != "" {
			fmt.Fprintf(&b, "%s:%d:%d: %s", m.Location.File, m.Location.Line, m.Location.Column+1, m.Text)
		} else {
			b.WriteString(m.Text)
		}
	}
	return errors.New(b.String())
}
