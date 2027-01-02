package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// A plugin's native code goes into the host's sources with a registry, and
// what it asks of the app adds up.
func TestMobilePlugins(t *testing.T) {
	dir := t.TempDir()
	write := func(name, s string) {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(s), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("ios/A.swift", "class APlugin {}")
	write("android/A.kt", "class APlugin")
	ps := mobilePlugins{
		{ID: "a", dir: dir,
			IOS:     &pluginIOS{Sources: []string{"ios/*.swift"}, Class: "APlugin", Frameworks: []string{"CoreLocation"}, InfoPlist: map[string]any{"UIBackgroundModes": []any{"audio"}, "K": "v"}},
			Android: &pluginAndroid{Sources: []string{"android/*.kt"}, Class: "APlugin", Permissions: []string{"CAMERA"}, Dependencies: []string{"x:y:1"}}},
		{ID: "b", dir: dir,
			IOS:     &pluginIOS{Class: "BPlugin", Frameworks: []string{"CoreLocation", "Photos"}, InfoPlist: map[string]any{"UIBackgroundModes": []any{"fetch"}}},
			Android: &pluginAndroid{Class: "BPlugin", Dependencies: []string{"x:y:1", "z:w:2"}, Application: []string{"<service />"}}},
	}
	swift := t.TempDir()
	if err := ps.writeSwift(swift); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(swift, "Plugin_a_A.swift")); err != nil {
		t.Error(err)
	}
	reg, _ := os.ReadFile(filepath.Join(swift, "PluginRegistry.swift"))
	if !strings.Contains(string(reg), `PluginHost.register("a", APlugin())`) || !strings.Contains(string(reg), `PluginHost.register("b", BPlugin())`) {
		t.Errorf("registry: %s", reg)
	}
	if got := ps.frameworks(); len(got) != 2 {
		t.Errorf("frameworks: %v", got)
	}
	if got := ps.infoPlist("dev.iuf.x")["UIBackgroundModes"].([]any); len(got) != 2 {
		t.Errorf("background modes: %v", got)
	}
	kt := t.TempDir()
	if err := os.WriteFile(filepath.Join(kt, "Plugin_gone_X.kt"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := ps.writeKotlin(kt); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(kt, "Plugin_gone_X.kt")); err == nil {
		t.Error("a plugin no longer imported stays")
	}
	if _, err := os.Stat(filepath.Join(kt, "Plugin_a_A.kt")); err != nil {
		t.Error(err)
	}
	if got := ps.dependencies(); len(got) != 2 {
		t.Errorf("dependencies: %v", got)
	}
	m := string(androidManifest(&Config{}, ps))
	if !strings.Contains(m, "android.permission.CAMERA") || !strings.Contains(m, "<service />") {
		t.Errorf("manifest: %s", m)
	}
	// A package may not reach outside itself.
	bad := &mobilePlugin{ID: "c", dir: dir}
	if _, err := bad.sourcesOf([]string{"../x.swift"}); err == nil {
		t.Error("a source outside the package")
	}
}

// What decides whether Gradle runs changes with what an APK holds, not with the
// app's Go code.
func TestSwiftStamp(t *testing.T) {
	dir := t.TempDir()
	src := filepath.Join(dir, "a.swift")
	if err := os.WriteFile(src, []byte("a"), 0o644); err != nil {
		t.Fatal(err)
	}
	obj := filepath.Join(t.TempDir(), "host.o")
	if swiftCompiled(dir, "arm64", obj) {
		t.Error("nothing compiled yet")
	}
	if err := os.WriteFile(obj, nil, 0o644); err != nil {
		t.Fatal(err)
	}
	noteSwiftCompiled(dir, "arm64", obj)
	if !swiftCompiled(dir, "arm64", obj) {
		t.Error("just compiled")
	}
	if swiftCompiled(dir, "x86_64", obj) {
		t.Error("another target")
	}
	if err := os.WriteFile(src, []byte("b"), 0o644); err != nil {
		t.Fatal(err)
	}
	if swiftCompiled(dir, "arm64", obj) {
		t.Error("a source changed")
	}
}

func TestBackgroundAudioOptIn(t *testing.T) {
	for _, app := range []string{"background-audio", "counter-native"} {
		want := app == "background-audio"
		root, err := filepath.Abs(filepath.Join("..", "..", "examples", app))
		if err != nil {
			t.Fatal(err)
		}
		config, err := loadConfig(root)
		if err != nil {
			t.Fatal(err)
		}
		for _, target := range []string{"ios", "android"} {
			plugins, err := config.mobilePlugins(target)
			if err != nil {
				t.Fatal(err)
			}
			dir := t.TempDir()
			if target == "ios" {
				err = plugins.writeSwift(dir)
				if slices.Contains(plugins.frameworks(), "MediaPlayer") != want {
					t.Errorf("%s: MediaPlayer framework", app)
				}
				modes, _ := plugins.infoPlist(config.Identifier)["UIBackgroundModes"].([]any)
				if slices.Contains(modes, any("audio")) != want {
					t.Errorf("%s: audio background mode", app)
				}
			} else {
				err = plugins.writeKotlin(dir)
				manifest := string(androidManifest(config, plugins))
				for _, declaration := range []string{"android.permission.FOREGROUND_SERVICE\"", "android.permission.FOREGROUND_SERVICE_MEDIA_PLAYBACK", "dev.iuf.BackgroundAudioService", "android:foregroundServiceType=\"mediaPlayback\""} {
					if strings.Contains(manifest, declaration) != want {
						t.Errorf("%s: %s", app, declaration)
					}
				}
			}
			if err != nil {
				t.Fatal(err)
			}
			files, err := filepath.Glob(filepath.Join(dir, "Plugin_backgroundaudio_*"))
			if err != nil || (len(files) != 0) != want {
				t.Errorf("%s %s sources: %v, %v", app, target, files, err)
			}
		}
	}
}

func TestPluginIOSExtensionsAndExpansion(t *testing.T) {
	ps := mobilePlugins{
		{
			ID: "sharetarget",
			IOS: &pluginIOS{
				Class: "ShareTargetPlugin",
				InfoPlist: map[string]any{
					"NSUserActivityTypes": []any{"INSendMessageIntent"},
					"IUFShareAppGroup":    "group.$(IDENTIFIER)",
				},
				Entitlements: map[string]any{
					"com.apple.security.application-groups": []any{"group.$(IDENTIFIER)"},
				},
				Extensions: []pluginIOSExtension{
					{
						Name:             "ShareExtension",
						IdentifierSuffix: "share",
					},
				},
			},
		},
		{
			ID: "other",
			IOS: &pluginIOS{
				Class: "OtherPlugin",
				InfoPlist: map[string]any{
					"NSUserActivityTypes": []any{"INSendMessageIntent", "dev.iuf.other"},
				},
				Entitlements: map[string]any{
					"com.apple.security.application-groups": []any{"group.$(IDENTIFIER)"},
				},
			},
		},
	}

	info := ps.infoPlist("dev.iuf.app.dev")
	if got := info["IUFShareAppGroup"]; got != "group.dev.iuf.app.dev" {
		t.Fatalf("IUFShareAppGroup = %v, want group.dev.iuf.app.dev", got)
	}
	activities := info["NSUserActivityTypes"].([]any)
	if !slices.Equal(activities, []any{"INSendMessageIntent", "dev.iuf.other"}) {
		t.Fatalf("NSUserActivityTypes = %v", activities)
	}
	mergePluginPlist(info, map[string]any{"NSUserActivityTypes": []any{"dev.iuf.window"}}, "dev.iuf.app.dev", "myscheme")
	activities = info["NSUserActivityTypes"].([]any)
	if !slices.Equal(activities, []any{"INSendMessageIntent", "dev.iuf.other", "dev.iuf.window"}) {
		t.Fatalf("merged NSUserActivityTypes = %v", activities)
	}

	ent := ps.entitlements("dev.iuf.app.dev")
	groups := ent["com.apple.security.application-groups"].([]any)
	if !slices.Equal(groups, []any{"group.dev.iuf.app.dev"}) {
		t.Fatalf("application-groups = %v", groups)
	}

	c := &Config{Identifier: "dev.iuf.app"}
	dc := devConfig(c)
	exts, err := pluginIOSExtensions(c, dc, ps, nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(exts) != 1 || exts[0].id != "dev.iuf.app.dev.share" || exts[0].name != "ShareExtension.appex" {
		t.Fatalf("pluginIOSExtensions = %+v", exts)
	}
	if _, err := pluginIOSExtensions(c, dc, ps, exts); err == nil {
		t.Fatal("expected collision error for duplicate extension name")
	}

	// Verify plugin CFBundleURLTypes merges alongside the app's own URL schemes.
	appInfo := map[string]any{
		"CFBundleURLTypes": []any{
			map[string]any{"CFBundleURLName": "dev.iuf.app", "CFBundleURLSchemes": []any{"myapp"}},
		},
	}
	pluginURLs := map[string]any{
		"CFBundleURLTypes": []any{
			map[string]any{"CFBundleURLName": "dev.iuf.sharetarget", "CFBundleURLSchemes": []any{"iufshare.$(IDENTIFIER)"}},
		},
	}
	mergePluginPlist(appInfo, pluginURLs, "dev.iuf.app.dev", "")
	urlTypes := appInfo["CFBundleURLTypes"].([]any)
	if len(urlTypes) != 2 {
		t.Fatalf("CFBundleURLTypes = %v, want 2 entries", urlTypes)
	}
	gotPluginScheme := urlTypes[1].(map[string]any)["CFBundleURLSchemes"].([]any)[0]
	if gotPluginScheme != "iufshare.dev.iuf.app.dev" {
		t.Fatalf("plugin URL scheme = %v, want iufshare.dev.iuf.app.dev", gotPluginScheme)
	}

	// Verify URL scheme resolution: fallback when empty, reuse urlSchemes[0]
	// when present, and honor ios.infoPlist[URLSchemeKey] override.
	sharePlugin := &mobilePlugin{
		ID: "sharetarget",
		IOS: &pluginIOS{
			DefaultURLScheme: "iufshare.$(IDENTIFIER)",
			Extensions:       []pluginIOSExtension{{Name: "ShareExtension", IdentifierSuffix: "share", URLSchemeKey: "IUFShareURLScheme"}},
		},
	}
	sharePlugins := mobilePlugins{sharePlugin}
	extDef := &sharePlugin.IOS.Extensions[0]

	// 1. No urlSchemes -> registers default iufshare.<id>.
	noSchemeCfg := &Config{Identifier: "dev.iuf.app"}
	if s, fb := resolveURLScheme(noSchemeCfg, sharePlugin, extDef); s != "iufshare.dev.iuf.app" || !fb {
		t.Fatalf("resolveURLScheme(none) = (%q, %v), want (iufshare.dev.iuf.app, true)", s, fb)
	}
	infoNoScheme := map[string]any{}
	sharePlugins.addDefaultURLSchemes(infoNoScheme, noSchemeCfg)
	if got := infoNoScheme["CFBundleURLTypes"].([]any)[0].(map[string]any)["CFBundleURLSchemes"].([]any)[0]; got != "iufshare.dev.iuf.app" {
		t.Fatalf("fallback CFBundleURLTypes scheme = %v, want iufshare.dev.iuf.app", got)
	}

	// 2. App already has urlSchemes -> reuses first scheme, adds no extra scheme.
	reuseCfg := &Config{Identifier: "dev.iuf.app", URLSchemes: []string{"myapp"}}
	if s, fb := resolveURLScheme(reuseCfg, sharePlugin, extDef); s != "myapp" || fb {
		t.Fatalf("resolveURLScheme(reuse) = (%q, %v), want (myapp, false)", s, fb)
	}
	infoReuse := map[string]any{}
	sharePlugins.addDefaultURLSchemes(infoReuse, reuseCfg)
	if _, added := infoReuse["CFBundleURLTypes"]; added {
		t.Fatalf("expected no extra CFBundleURLTypes when app already has urlSchemes, got %v", infoReuse["CFBundleURLTypes"])
	}

	// 3. Explicit override via ios.infoPlist.IUFShareURLScheme -> uses override, adds no extra scheme.
	overrideCfg := &Config{
		Identifier: "dev.iuf.app",
		URLSchemes: []string{"myapp", "myshare"},
		IOS:        IOS{InfoPlist: map[string]any{"IUFShareURLScheme": "myshare"}},
	}
	if s, fb := resolveURLScheme(overrideCfg, sharePlugin, extDef); s != "myshare" || fb {
		t.Fatalf("resolveURLScheme(override) = (%q, %v), want (myshare, false)", s, fb)
	}
	infoOverride := map[string]any{}
	sharePlugins.addDefaultURLSchemes(infoOverride, overrideCfg)
	if _, added := infoOverride["CFBundleURLTypes"]; added {
		t.Fatalf("expected no extra CFBundleURLTypes when override is set, got %v", infoOverride["CFBundleURLTypes"])
	}

	// Verify app group resolution: defaults to DefaultAppGroup, honors
	// ios.infoPlist[AppGroupKey] override, and deduplicates across plugins.
	groupPlugin := &mobilePlugin{
		ID: "sharetarget",
		IOS: &pluginIOS{
			DefaultAppGroup: "group.$(IDENTIFIER)",
			AppGroupKey:     "IUFShareAppGroup",
			InfoPlist:       map[string]any{"IUFShareAppGroup": "$(APP_GROUP)"},
			Entitlements:    map[string]any{"com.apple.security.application-groups": []any{"$(APP_GROUP)"}},
		},
	}
	otherGroupPlugin := &mobilePlugin{
		ID: "solian",
		IOS: &pluginIOS{
			Entitlements: map[string]any{"com.apple.security.application-groups": []any{"group.solsynth.solian.next"}},
		},
	}
	groupPlugins := mobilePlugins{groupPlugin, otherGroupPlugin}
	if got := resolveAppGroup(&Config{Identifier: "dev.iuf.app"}, groupPlugin); got != "group.dev.iuf.app" {
		t.Fatalf("resolveAppGroup(default) = %q, want group.dev.iuf.app", got)
	}
	customGroupCfg := &Config{
		Identifier: "dev.solsynth.solian.next",
		IOS:        IOS{InfoPlist: map[string]any{"IUFShareAppGroup": "group.solsynth.solian.next"}},
	}
	if got := resolveAppGroup(customGroupCfg, groupPlugin); got != "group.solsynth.solian.next" {
		t.Fatalf("resolveAppGroup(override) = %q, want group.solsynth.solian.next", got)
	}
	mergedGroupEnt := groupPlugins.entitlementsFor(customGroupCfg)
	if got := mergedGroupEnt["com.apple.security.application-groups"].([]any); !slices.Equal(got, []any{"group.solsynth.solian.next"}) {
		t.Fatalf("merged application-groups = %v, want [group.solsynth.solian.next]", got)
	}
	if got := groupPlugins.infoPlistFor(customGroupCfg)["IUFShareAppGroup"]; got != "group.solsynth.solian.next" {
		t.Fatalf("infoPlistFor IUFShareAppGroup = %v, want group.solsynth.solian.next", got)
	}

	// Verify URL scheme expansion works in nested plist maps.
	raw := map[string]any{"nested": map[string]any{"scheme": "$(URL_SCHEME)"}}
	out := expandVars(raw, "dev.iuf.app", "iufshare").(map[string]any)
	if got := out["nested"].(map[string]any)["scheme"]; got != "iufshare" {
		t.Fatalf("expanded scheme = %v, want iufshare", got)
	}
}
