package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"sort"
	"strings"
)

// mobilePlugin is what a package tells the CLI of its native code for phones,
// in its iuf-plugin.json, beside the libraries it may name:
//
//	{"mobile": {
//		"id": "location",
//		"ios": {
//			"sources": ["ios/*.swift"], "class": "LocationPlugin",
//			"frameworks": ["CoreLocation"],
//			"infoPlist": {"NSLocationWhenInUseUsageDescription": "Shows where you are."}
//		},
//		"android": {
//			"sources": ["android/*.kt"], "class": "LocationPlugin",
//			"permissions": ["ACCESS_FINE_LOCATION"],
//			"dependencies": ["androidx.biometric:biometric:1.1.0"],
//			"application": ["<service android:name=\"...\" />"]
//		}
//	}}
//
// Native code with its own types, which Go calls as any other Go
// interface, is a native module instead (see docs/native-modules.md).
//
// The Swift compiles into the host's module, the Kotlin into its package
// dev.iuf, and they implement IUFPlugin: Go reaches them by id, with
// iuf.Native. An app that does not import the package has none of it.
type mobilePlugin struct {
	ID      string         `json:"id"`
	IOS     *pluginIOS     `json:"ios"`
	Android *pluginAndroid `json:"android"`

	dir string
}

type pluginIOS struct {
	Sources    []string       `json:"sources"`
	Class      string         `json:"class"`
	Frameworks []string       `json:"frameworks"`
	InfoPlist  map[string]any `json:"infoPlist"`
	// Entitlements are what its code needs the app signed with: a simulator's
	// build has them as they are, and a device's from the provisioning profile,
	// which must have the capability.
	Entitlements map[string]any `json:"entitlements"`
	// Extensions are iOS app extensions (such as a Share Extension) that the
	// CLI compiles with swiftc and embeds in PlugIns/<Name>.appex.
	Extensions []pluginIOSExtension `json:"extensions"`
	// DefaultURLScheme is registered in the host's CFBundleURLTypes and used
	// as $(URL_SCHEME) when the app declares no urlSchemes (and no extension
	// urlSchemeKey override). $(IDENTIFIER) expands to the bundle identifier.
	DefaultURLScheme string `json:"defaultURLScheme,omitempty"`
	// DefaultAppGroup is expanded as $(APP_GROUP) in entitlements and
	// Info.plist when no appGroupKey override is set in ios.infoPlist.
	DefaultAppGroup string `json:"defaultAppGroup,omitempty"`
	// AppGroupKey names an optional ios.infoPlist string key that overrides
	// $(APP_GROUP) for this plugin and its extensions.
	AppGroupKey string `json:"appGroupKey,omitempty"`
}

type pluginIOSExtension struct {
	Name             string         `json:"name"`
	IdentifierSuffix string         `json:"identifierSuffix"`
	Sources          []string       `json:"sources"`
	Frameworks       []string       `json:"frameworks"`
	InfoPlist        map[string]any `json:"infoPlist"`
	Entitlements     map[string]any `json:"entitlements"`
	// URLSchemeKey names an optional ios.infoPlist string key that overrides
	// $(URL_SCHEME) for this extension (for example when picking a non-first
	// entry from urlSchemes).
	URLSchemeKey string `json:"urlSchemeKey,omitempty"`
}

type pluginAndroid struct {
	Sources      []string `json:"sources"`
	Class        string   `json:"class"`
	Permissions  []string `json:"permissions"`
	Dependencies []string `json:"dependencies"`
	// Application are XML fragments the manifest's <application> takes.
	Application []string `json:"application"`
}

// mobilePlugins are the plugins of an app, in the order of their ids.
type mobilePlugins []*mobilePlugin

var pluginName = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_]*$`)

// mobilePlugins lists the native code of the packages the app imports, for
// goos: ios or android.
func (c *Config) mobilePlugins(goos string) (mobilePlugins, error) {
	dirs, err := c.packageDirs(goos, "arm64")
	if err != nil {
		return nil, err
	}
	seen := map[string]bool{}
	var out mobilePlugins
	for _, dir := range dirs {
		data, err := os.ReadFile(filepath.Join(dir, pluginFile))
		if errors.Is(err, fs.ErrNotExist) {
			continue
		} else if err != nil {
			return nil, err
		}
		var f struct {
			Mobile *mobilePlugin `json:"mobile"`
		}
		if err := json.Unmarshal(data, &f); err != nil {
			return nil, fmt.Errorf("%s: %w", filepath.Join(dir, pluginFile), err)
		}
		p := f.Mobile
		if p == nil || seen[p.ID] {
			continue
		}
		if !pluginName.MatchString(p.ID) {
			return nil, fmt.Errorf("%s: mobile.id %q must be a name", filepath.Join(dir, pluginFile), p.ID)
		}
		if p.IOS != nil && !pluginName.MatchString(p.IOS.Class) {
			return nil, fmt.Errorf("%s: mobile.ios.class %q must be a name", filepath.Join(dir, pluginFile), p.IOS.Class)
		}
		if p.IOS != nil {
			for i, ext := range p.IOS.Extensions {
				if !pluginName.MatchString(ext.Name) {
					return nil, fmt.Errorf("%s: mobile.ios.extensions[%d].name %q must be a name", filepath.Join(dir, pluginFile), i, ext.Name)
				}
				if !pluginName.MatchString(ext.IdentifierSuffix) {
					return nil, fmt.Errorf("%s: mobile.ios.extensions[%d].identifierSuffix %q must be a name", filepath.Join(dir, pluginFile), i, ext.IdentifierSuffix)
				}
			}
		}
		if p.Android != nil && !pluginName.MatchString(p.Android.Class) {
			return nil, fmt.Errorf("%s: mobile.android.class %q must be a name", filepath.Join(dir, pluginFile), p.Android.Class)
		}
		seen[p.ID] = true
		p.dir = dir
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

// listEnv is the environment that go list sees the packages of goos with:
// phones link with cgo, without which it stops at the main package.
func listEnv(goos, goarch string) []string {
	env := []string{"GOOS=" + goos, "GOARCH=" + goarch}
	if goos == "ios" || goos == "android" {
		env = append(env, "CGO_ENABLED=1")
	}
	return env
}

// sourcesOf returns the files of a plugin's patterns, within its directory.
func (p *mobilePlugin) sourcesOf(patterns []string) ([]string, error) {
	var out []string
	for _, pat := range patterns {
		if strings.Contains(pat, "..") || filepath.IsAbs(pat) {
			return nil, fmt.Errorf("plugin %s: %q is outside its package", p.ID, pat)
		}
		m, err := filepath.Glob(filepath.Join(p.dir, filepath.FromSlash(pat)))
		if err != nil {
			return nil, err
		}
		out = append(out, m...)
	}
	return out, nil
}

// writeSwift puts the plugins' Swift in the host's sources, and the registry
// that registers them.
func (ps mobilePlugins) writeSwift(dir string) error {
	var reg strings.Builder
	reg.WriteString("// Written by iuf build: the plugins the app's packages name.\nfunc registerPlugins() {\n")
	for _, p := range ps {
		if p.IOS == nil {
			continue
		}
		files, err := p.sourcesOf(p.IOS.Sources)
		if err != nil {
			return err
		}
		for _, f := range files {
			data, err := os.ReadFile(f)
			if err != nil {
				return err
			}
			name := "Plugin_" + p.ID + "_" + filepath.Base(f)
			if err := os.WriteFile(filepath.Join(dir, name), data, 0o644); err != nil {
				return err
			}
		}
		fmt.Fprintf(&reg, "    PluginHost.register(%q, %s())\n", p.ID, p.IOS.Class)
	}
	reg.WriteString("}\n")
	return os.WriteFile(filepath.Join(dir, "PluginRegistry.swift"), []byte(reg.String()), 0o644)
}

// writeKotlin puts the plugins' Kotlin in the host's sources, and the registry
// that registers them.
func (ps mobilePlugins) writeKotlin(dir string) error {
	gone, _ := filepath.Glob(filepath.Join(dir, "Plugin_*"))
	for _, f := range gone {
		os.Remove(f)
	}
	var reg strings.Builder
	reg.WriteString("// Written by iuf build: the plugins the app's packages name.\npackage dev.iuf\n\ninternal fun registerPlugins() {\n")
	for _, p := range ps {
		if p.Android == nil {
			continue
		}
		files, err := p.sourcesOf(p.Android.Sources)
		if err != nil {
			return err
		}
		for _, f := range files {
			data, err := os.ReadFile(f)
			if err != nil {
				return err
			}
			name := "Plugin_" + p.ID + "_" + filepath.Base(f)
			if _, err := writeIfChanged(filepath.Join(dir, name), data); err != nil {
				return err
			}
		}
		fmt.Fprintf(&reg, "    PluginHost.register(%q, %s())\n", p.ID, p.Android.Class)
	}
	reg.WriteString("}\n")
	_, err := writeIfChanged(filepath.Join(dir, "PluginRegistry.kt"), []byte(reg.String()))
	return err
}

// entitlements are what the plugins need the app signed with. $(IDENTIFIER)
// in string values expands to identifier. Lists merge without duplicates.
func (ps mobilePlugins) entitlements(identifier string) map[string]any {
	return ps.entitlementsFor(&Config{Identifier: identifier})
}

// entitlementsFor is entitlements with dc's full variable expansion (including
// $(APP_GROUP) overrides from dc.IOS.InfoPlist).
func (ps mobilePlugins) entitlementsFor(dc *Config) map[string]any {
	out := map[string]any{}
	for _, p := range ps {
		if p.IOS != nil {
			mergePluginPlistWithVars(out, p.IOS.Entitlements, dc.Identifier, "", resolveAppGroup(dc, p))
		}
	}
	return out
}

func (ps mobilePlugins) frameworks() []string {
	var out []string
	for _, p := range ps {
		if p.IOS != nil {
			for _, f := range p.IOS.Frameworks {
				if !slices.Contains(out, f) {
					out = append(out, f)
				}
			}
		}
	}
	return out
}

// expandVars puts the app's identifier and first URL scheme in v's strings.
func expandVars(v any, identifier, urlScheme string) any {
	return expandPluginVars(v, identifier, urlScheme, "")
}

// expandPluginVars puts the app's identifier, URL scheme, and app group in v's strings.
func expandPluginVars(v any, identifier, urlScheme, appGroup string) any {
	switch v := v.(type) {
	case string:
		s := strings.ReplaceAll(v, "$(IDENTIFIER)", identifier)
		s = strings.ReplaceAll(s, "$(URL_SCHEME)", urlScheme)
		return strings.ReplaceAll(s, "$(APP_GROUP)", appGroup)
	case []any:
		out := make([]any, len(v))
		for i, x := range v {
			out[i] = expandPluginVars(x, identifier, urlScheme, appGroup)
		}
		return out
	case map[string]any:
		out := make(map[string]any, len(v))
		for k, x := range v {
			out[k] = expandPluginVars(x, identifier, urlScheme, appGroup)
		}
		return out
	}
	return v
}

// mergePluginPlist copies src into dst, expanding $(IDENTIFIER) and $(URL_SCHEME).
// List values are appended without duplicates.
func mergePluginPlist(dst, src map[string]any, identifier, urlScheme string) {
	mergePluginPlistWithVars(dst, src, identifier, urlScheme, "")
}

// mergePluginPlistWithVars copies src into dst, expanding $(IDENTIFIER),
// $(URL_SCHEME), and $(APP_GROUP). List values are appended without duplicates.
func mergePluginPlistWithVars(dst, src map[string]any, identifier, urlScheme, appGroup string) {
	for k, v := range src {
		v = expandPluginVars(v, identifier, urlScheme, appGroup)
		if list, ok := v.([]any); ok {
			if old, ok := dst[k].([]any); ok {
				merged := slices.Clone(old)
				for _, item := range list {
					if !slices.ContainsFunc(merged, func(x any) bool { return reflect.DeepEqual(x, item) }) {
						merged = append(merged, item)
					}
				}
				dst[k] = merged
				continue
			}
		}
		dst[k] = v
	}
}

// resolveAppGroup returns the App Group ID for p's $(APP_GROUP) placeholder,
// preferring dc.IOS.InfoPlist[p.IOS.AppGroupKey] over p.IOS.DefaultAppGroup.
func resolveAppGroup(dc *Config, p *mobilePlugin) string {
	if p == nil || p.IOS == nil {
		return ""
	}
	if p.IOS.AppGroupKey != "" && dc != nil {
		if s, ok := dc.IOS.InfoPlist[p.IOS.AppGroupKey].(string); ok {
			if s = strings.TrimSpace(s); s != "" {
				return s
			}
		}
	}
	if def := strings.TrimSpace(p.IOS.DefaultAppGroup); def != "" {
		id := ""
		if dc != nil {
			id = dc.Identifier
		}
		return expandVars(def, id, "").(string)
	}
	return ""
}

// resolveURLScheme returns the URL scheme for a plugin extension's
// $(URL_SCHEME) placeholder and whether it comes from the plugin's
// DefaultURLScheme fallback (and therefore must be added to CFBundleURLTypes).
func resolveURLScheme(dc *Config, p *mobilePlugin, ext *pluginIOSExtension) (scheme string, isFallback bool) {
	if ext != nil && ext.URLSchemeKey != "" {
		if s, ok := dc.IOS.InfoPlist[ext.URLSchemeKey].(string); ok {
			if s = strings.TrimSpace(s); s != "" {
				return s, false
			}
		}
	}
	if len(dc.URLSchemes) > 0 && strings.TrimSpace(dc.URLSchemes[0]) != "" {
		return strings.TrimSpace(dc.URLSchemes[0]), false
	}
	if p != nil && p.IOS != nil && strings.TrimSpace(p.IOS.DefaultURLScheme) != "" {
		return expandVars(strings.TrimSpace(p.IOS.DefaultURLScheme), dc.Identifier, "").(string), true
	}
	return "", false
}

// addDefaultURLSchemes registers each plugin's DefaultURLScheme in
// info["CFBundleURLTypes"] only when the app has not supplied its own URL
// scheme (via urlSchemes or an extension's urlSchemeKey override).
func (ps mobilePlugins) addDefaultURLSchemes(info map[string]any, dc *Config) {
	for _, p := range ps {
		if p.IOS == nil || strings.TrimSpace(p.IOS.DefaultURLScheme) == "" {
			continue
		}
		needsFallback := false
		if len(p.IOS.Extensions) == 0 {
			_, needsFallback = resolveURLScheme(dc, p, nil)
		} else {
			for i := range p.IOS.Extensions {
				if _, fb := resolveURLScheme(dc, p, &p.IOS.Extensions[i]); fb {
					needsFallback = true
					break
				}
			}
		}
		if !needsFallback {
			continue
		}
		scheme := expandVars(strings.TrimSpace(p.IOS.DefaultURLScheme), dc.Identifier, "").(string)
		mergePluginPlist(info, map[string]any{
			"CFBundleURLTypes": []any{
				map[string]any{
					"CFBundleURLName":    "dev.iuf." + p.ID,
					"CFBundleURLSchemes": []any{scheme},
				},
			},
		}, dc.Identifier, scheme)
	}
}

// infoPlist is what the plugins add to the app's Info.plist. Lists add up, as
// the background modes that several ask for. $(IDENTIFIER) in a string is the
// app's, for what the system wants prefixed with it.
func (ps mobilePlugins) infoPlist(identifier string) map[string]any {
	return ps.infoPlistFor(&Config{Identifier: identifier})
}

// infoPlistFor is infoPlist with dc's full variable expansion (including
// $(APP_GROUP) overrides from dc.IOS.InfoPlist).
func (ps mobilePlugins) infoPlistFor(dc *Config) map[string]any {
	out := map[string]any{}
	for _, p := range ps {
		if p.IOS == nil {
			continue
		}
		mergePluginPlistWithVars(out, p.IOS.InfoPlist, dc.Identifier, "", resolveAppGroup(dc, p))
	}
	return out
}

func (ps mobilePlugins) permissions() []string {
	var out []string
	for _, p := range ps {
		if p.Android != nil {
			out = append(out, p.Android.Permissions...)
		}
	}
	return out
}

func (ps mobilePlugins) dependencies() []string {
	var out []string
	for _, p := range ps {
		if p.Android != nil {
			for _, d := range p.Android.Dependencies {
				if !slices.Contains(out, d) {
					out = append(out, d)
				}
			}
		}
	}
	return out
}

func (ps mobilePlugins) manifestApplication() []string {
	var out []string
	for _, p := range ps {
		if p.Android != nil {
			out = append(out, p.Android.Application...)
		}
	}
	return out
}
