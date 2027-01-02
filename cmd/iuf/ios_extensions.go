package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
)

// App extensions (ios.extensions) are bundles the app builds apart, as a
// Network Extension's packet tunnel built with Xcode. The CLI copies each
// into the app's PlugIns/ and signs it, before the app, with its own
// provisioning profile, embedded in it, and that profile's entitlements.

// iosExtension is an extension of ios.extensions, or one declared by a mobile
// plugin, as the app carries it.
type iosExtension struct {
	src       string // the .appex or .app (empty when built from pluginExt)
	name      string // its directory in PlugIns or Watch
	srcID     string // the identifier it was built with
	id        string // its identifier in the app, which a development app's changes
	embedDir  string // PlugIns (default) or Watch
	config    IOSExtension
	prof      *profile // what signs it for devices
	plugin    *mobilePlugin
	pluginExt *pluginIOSExtension
}

func (e *iosExtension) dir() string {
	if e.embedDir != "" {
		return e.embedDir
	}
	return "PlugIns"
}

func (e *iosExtension) watch() bool { return e.dir() == "Watch" }

// iosExtensions reads the extensions of c's ios.extensions for the app dc
// bundles, c's or its development app.
func iosExtensions(c, dc *Config) ([]*iosExtension, error) {
	var out []*iosExtension
	for i, e := range c.IOS.Extensions {
		src := c.path(e.Path)
		raw, err := os.ReadFile(filepath.Join(src, "Info.plist"))
		if err != nil {
			return nil, fmt.Errorf("ios.extensions[%d]: %s is not a built app extension: %v", i, e.Path, err)
		}
		js, err := plistToJSON(raw)
		if err != nil {
			return nil, fmt.Errorf("ios.extensions[%d]: %s's Info.plist: %v", i, e.Path, err)
		}
		var info struct{ CFBundleIdentifier string }
		if err := json.Unmarshal(js, &info); err != nil {
			return nil, fmt.Errorf("ios.extensions[%d]: %s's Info.plist: %v", i, e.Path, err)
		}
		id, err := extensionIdentifier(c.Identifier, dc.Identifier, info.CFBundleIdentifier)
		if err != nil {
			return nil, fmt.Errorf("ios.extensions[%d]: %s: %v", i, e.Path, err)
		}
		out = append(out, &iosExtension{src: src, name: filepath.Base(src), srcID: info.CFBundleIdentifier, id: id, embedDir: "PlugIns", config: e})
	}
	if w := c.IOS.WatchApp; w != nil {
		src := c.path(w.Path)
		raw, err := os.ReadFile(filepath.Join(src, "Info.plist"))
		if err != nil {
			return nil, fmt.Errorf("ios.watchApp: %s is not a built watch app: %v", w.Path, err)
		}
		js, err := plistToJSON(raw)
		if err != nil {
			return nil, fmt.Errorf("ios.watchApp: %s's Info.plist: %v", w.Path, err)
		}
		var info struct{ CFBundleIdentifier string }
		if err := json.Unmarshal(js, &info); err != nil {
			return nil, fmt.Errorf("ios.watchApp: %s's Info.plist: %v", w.Path, err)
		}
		id, err := extensionIdentifier(c.Identifier, dc.Identifier, info.CFBundleIdentifier)
		if err != nil {
			return nil, fmt.Errorf("ios.watchApp: %s: %v", w.Path, err)
		}
		if !strings.HasSuffix(id, ".watchkitapp") {
			return nil, fmt.Errorf("ios.watchApp: %s: its identifier %q must end in .watchkitapp", w.Path, info.CFBundleIdentifier)
		}
		out = append(out, &iosExtension{src: src, name: filepath.Base(src), srcID: info.CFBundleIdentifier, id: id, embedDir: "Watch", config: *w})
	}
	return out, nil
}

// extensionIdentifier is the identifier in the app bundled as appID, of an
// extension built as id for the app identifier: iOS installs only the
// extensions whose identifiers start with their app's, so the development
// app, of an identifier of its own, carries them under it.
func extensionIdentifier(identifier, appID, id string) (string, error) {
	suffix, ok := strings.CutPrefix(id, identifier+".")
	if !ok || suffix == "" {
		return "", fmt.Errorf("its identifier %q does not start with %s, the app's and a dot", id, identifier+".")
	}
	return appID + "." + suffix, nil
}

// pluginIOSExtensions returns the app extensions declared by the app's iOS
// mobile plugins, appended without colliding with exts.
func pluginIOSExtensions(c, dc *Config, plugins mobilePlugins, existing []*iosExtension) ([]*iosExtension, error) {
	seen := map[string]bool{}
	for _, e := range existing {
		seen[filepath.Join(e.dir(), e.name)] = true
	}
	var out []*iosExtension
	for _, p := range plugins {
		if p.IOS == nil {
			continue
		}
		for i := range p.IOS.Extensions {
			ext := &p.IOS.Extensions[i]
			name := ext.Name + ".appex"
			key := filepath.Join("PlugIns", name)
			if seen[key] {
				return nil, fmt.Errorf("plugin %s: extension %s collides with another extension in PlugIns/", p.ID, name)
			}
			seen[key] = true
			id := dc.Identifier + "." + ext.IdentifierSuffix
			out = append(out, &iosExtension{
				name:      name,
				srcID:     id,
				id:        id,
				embedDir:  "PlugIns",
				plugin:    p,
				pluginExt: ext,
			})
		}
	}
	return out, nil
}

// buildPluginExtensions compiles each plugin-declared iOS extension into
// bundle/PlugIns/<Name>.appex with swiftc (-application-extension), writes its
// Info.plist, and on simulator embeds its entitlements in __TEXT,__entitlements.
func (t *iosToolchain) buildPluginExtensions(ctx context.Context, c, dc *Config, work, bundle string, infoBase map[string]any, exts []*iosExtension, debug bool) error {
	for _, e := range exts {
		if e.pluginExt == nil {
			continue
		}
		ext := e.pluginExt
		urlScheme, _ := resolveURLScheme(dc, e.plugin, ext)
		appGroup := resolveAppGroup(dc, e.plugin)
		files, err := e.plugin.sourcesOf(ext.Sources)
		if err != nil {
			return err
		}
		if len(files) == 0 {
			return fmt.Errorf("plugin %s: extension %s has no Swift sources", e.plugin.ID, ext.Name)
		}
		dst := filepath.Join(bundle, e.dir(), e.name)
		if err := os.RemoveAll(dst); err != nil {
			return err
		}
		if err := os.MkdirAll(dst, 0o755); err != nil {
			return err
		}
		args := []string{
			"--sdk", t.sdkName, "swiftc",
			"-parse-as-library",
			"-module-name", ext.Name,
			"-target", t.target,
			"-sdk", t.sdk,
			"-application-extension",
			"-Xlinker", "-e", "-Xlinker", "_NSExtensionMain",
			"-o", filepath.Join(dst, ext.Name),
		}
		if !debug {
			args = append(args, "-O")
		}
		frameworks := []string{"UIKit", "Foundation"}
		for _, f := range ext.Frameworks {
			if !slices.Contains(frameworks, f) {
				frameworks = append(frameworks, f)
			}
		}
		for _, f := range frameworks {
			args = append(args, "-framework", f)
		}
		if t.simulator {
			ent := map[string]any{}
			mergePluginPlistWithVars(ent, ext.Entitlements, dc.Identifier, urlScheme, appGroup)
			ent["application-identifier"] = e.id
			ent["keychain-access-groups"] = []any{e.id}
			entPath := filepath.Join(work, "ext-"+ext.Name+".entitlements")
			if err := os.WriteFile(entPath, plistBytes(ent), 0o644); err != nil {
				return err
			}
			args = append(args, "-Xlinker", "-sectcreate", "-Xlinker", "__TEXT", "-Xlinker", "__entitlements", "-Xlinker", entPath)
		}
		args = append(args, files...)
		if out, err := exec.CommandContext(ctx, "xcrun", args...).CombinedOutput(); err != nil {
			return fmt.Errorf("swiftc %s failed: %v\n%s", e.name, err, bytes.TrimSpace(out))
		}
		info := map[string]any{
			"CFBundleIdentifier":            e.id,
			"CFBundleExecutable":            ext.Name,
			"CFBundleName":                  dc.Name,
			"CFBundleDisplayName":           dc.Name,
			"CFBundlePackageType":           "XPC!",
			"CFBundleShortVersionString":    dc.Version,
			"CFBundleVersion":               dc.IOS.buildNumber(dc.Version),
			"CFBundleInfoDictionaryVersion": "6.0",
			"CFBundleDevelopmentRegion":     "en",
			"MinimumOSVersion":              t.minimumVersion,
			"UIDeviceFamily":                []any{1.0, 2.0},
		}
		for _, k := range []string{
			"CFBundleSupportedPlatforms",
			"DTPlatformName", "DTPlatformVersion", "DTSDKName",
			"DTSDKBuild", "DTPlatformBuild", "DTXcode", "DTXcodeBuild", "DTCompiler",
		} {
			if v, ok := infoBase[k]; ok {
				info[k] = v
			}
		}
		mergePluginPlistWithVars(info, ext.InfoPlist, dc.Identifier, urlScheme, appGroup)
		if err := os.WriteFile(filepath.Join(dst, "Info.plist"), plistBytes(info), 0o644); err != nil {
			return err
		}
	}
	return nil
}

// embedExtensions copies the extensions into the bundle's PlugIns, without
// the signature and profile they were built with: IUF signs each with its
// own profile, or leaves both out of an unsigned build. Plugin-declared
// extensions are compiled directly by buildPluginExtensions.
func embedExtensions(bundle string, exts []*iosExtension) error {
	for _, e := range exts {
		if e.pluginExt != nil {
			continue
		}
		dst := filepath.Join(bundle, e.dir(), e.name)
		if err := os.RemoveAll(dst); err != nil {
			return err
		}
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := copyResource(e.src, dst); err != nil {
			return err
		}
		for _, stale := range []string{"_CodeSignature", "embedded.mobileprovision"} {
			if err := os.RemoveAll(filepath.Join(dst, stale)); err != nil {
				return err
			}
		}
		if e.id != e.srcID {
			if err := runQuiet("plutil", "-replace", "CFBundleIdentifier", "-string", e.id, filepath.Join(dst, "Info.plist")); err != nil {
				return err
			}
		}
		if e.watch() {
			companion := strings.TrimSuffix(e.id, ".watchkitapp")
			if err := runQuiet("plutil", "-replace", "WKCompanionAppBundleIdentifier", "-string", companion, filepath.Join(dst, "Info.plist")); err != nil {
				return err
			}
		}
	}
	return nil
}

// pickExtensionProfiles finds the provisioning profile of each extension
// for dist, as pickProfile does the app's, with the certificate of app,
// the app's profile: the bundle has one signing identity.
func pickExtensionProfiles(c *Config, exts []*iosExtension, dist, device string, app *profile) error {
	ids := map[string]string{app.identity: app.identityName}
	for i, e := range exts {
		want := profileWant{team: c.IOS.Team, identifier: e.id, dist: dist, device: device}
		if dist == c.IOS.Distribution {
			want.name = e.config.ProvisioningProfile // the release's, as ios.provisioningProfile
		}
		p, err := findProfile(c, want, ids, fmt.Sprintf("ios.extensions[%d].provisioningProfile", i))
		if err != nil {
			return fmt.Errorf("%s: %v", e.name, err)
		}
		e.prof = p
	}
	return nil
}

// extensionEntitlements are those an extension is signed with: the
// profile's, whose wildcard app ID becomes the extension's identifier id.
func (p *profile) extensionEntitlements(id string) map[string]any {
	ent := maps.Clone(p.entitlements)
	if ent == nil {
		ent = map[string]any{}
	}
	ent["application-identifier"] = p.appIDPrefix() + "." + id
	// A profile's domains are what it allows, "*", not what to claim.
	delete(ent, associatedDomainsKey)
	return ent
}

// signExtensions signs the extensions in the bundle's PlugIns for devices,
// each with its profile embedded and its entitlements, after its own
// frameworks.
func signExtensions(work, bundle string, exts []*iosExtension) error {
	for _, e := range exts {
		dir := filepath.Join(bundle, e.dir(), e.name)
		data, err := os.ReadFile(e.prof.path)
		if err != nil {
			return err
		}
		if err := os.WriteFile(filepath.Join(dir, "embedded.mobileprovision"), data, 0o644); err != nil {
			return err
		}
		ent := filepath.Join(work, "entitlements-"+strings.TrimSuffix(e.name, ".appex")+".plist")
		if err := os.WriteFile(ent, plistBytes(e.prof.extensionEntitlements(e.id)), 0o644); err != nil {
			return err
		}
		if err := signFrameworks(dir, e.prof.identity); err != nil {
			return err
		}
		if err := iosCodesign("--force", "--sign", e.prof.identity, "--entitlements", ent, "--generate-entitlement-der", dir); err != nil {
			return err
		}
	}
	return nil
}
