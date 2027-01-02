package express

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// releaseJSON returns an update response with an artifact for macos/arm64
// whose bytes are data and whose download_url is downloadURL.
func releaseJSON(data []byte, downloadURL string) string {
	sum := sha256.Sum256(data)
	return fmt.Sprintf(`{
		"update_available": true,
		"current_version": "1.0.0",
		"release": {
			"id": "rel-1",
			"version": "2.0.0",
			"title": "Maintenance release",
			"titles": {"en-US": "Maintenance release", "zh-CN": "维护版本"},
			"release_notes": "Bug fixes",
			"descriptions": {"en-US": "Bug fixes", "zh-CN": "错误修复"},
			"force_update": true,
			"artifacts": [
				{"id": "art-win", "platform": "windows", "architecture": "amd64", "download_url": "/artifacts/art-win/download", "size": 4, "sha256": %q},
				{"id": "art-mac", "platform": "macos", "architecture": "arm64", "download_url": %q, "size": %d, "sha256": %q}
			]
		}
	}`, hex.EncodeToString(sum[:]), downloadURL, len(data), hex.EncodeToString(sum[:]))
}

func TestDistributionCheck(t *testing.T) {
	data := []byte("data")
	var sawQuery string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/products/prod-1/update":
			sawQuery = r.URL.RawQuery
			w.Header().Set("Content-Type", "application/json")
			io.WriteString(w, releaseJSON(data, "/artifacts/art-mac/download"))
		case "/artifacts/art-mac/download":
			w.Write(data)
		default:
			http.NotFound(w, r)
		}
	}))
	defer srv.Close()

	d := distribution{
		baseURL: srv.URL, product: "prod-1", channel: "beta",
		platform: "macos", architecture: "arm64",
	}
	r, err := d.check(context.Background(), "1.0.0", "install-1", "zh-CN")
	if err != nil || r == nil {
		t.Fatalf("check = %+v, %v", r, err)
	}
	if r.version != "2.0.0" || !r.force {
		t.Errorf("release = %+v", r)
	}
	if r.notes != "## 维护版本\n\n错误修复" {
		t.Errorf("notes = %q", r.notes)
	}
	for _, want := range []string{
		"current_version=1.0.0", "channel=beta", "os=macos", "architecture=arm64",
		"installation_id=install-1", "locale=zh-CN",
	} {
		if !strings.Contains(sawQuery, want) {
			t.Errorf("query %q lacks %q", sawQuery, want)
		}
	}

	// The archive fetches the artifact's bytes from the resolved URL.
	rel, art, err := d.resolve(context.Background(), "1.0.0", "install-1", "en-US")
	if err != nil || rel == nil || art == nil {
		t.Fatalf("resolve = %+v, %+v, %v", rel, art, err)
	}
	if rel.Version != "2.0.0" || art.ID != "art-mac" {
		t.Errorf("resolve picked %+v, %+v", rel, art)
	}
	a, err := d.archiveOf(rel, art)
	if err != nil {
		t.Fatal(err)
	}
	if a.Version != "2.0.0" || a.Size != int64(len(data)) || a.SHA256 != hex.EncodeToString(func() []byte { s := sha256.Sum256(data); return s[:] }()) {
		t.Errorf("archive = %+v", a)
	}
	body, err := a.Open(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got, err := io.ReadAll(body)
	body.Close()
	if err != nil || string(got) != string(data) {
		t.Errorf("archive bytes = %q, %v", got, err)
	}
}

// checkRelease wires the plugin's active instance and its options to the
// distribution API: app version, locale, installation ID and target.
func TestCheckReleaseUsesOptions(t *testing.T) {
	data := []byte("data")
	var query string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query = r.URL.RawQuery
		w.Header().Set("Content-Type", "application/json")
		io.WriteString(w, releaseJSON(data, "/artifacts/art-mac/download"))
	}))
	defer srv.Close()

	opts := Options{BaseURL: srv.URL, Product: "prod-1", Channel: "beta", Platform: "macos", Architecture: "arm64"}
	oldCheck := check
	h := newHarness(t, opts)
	check = checkRelease
	active.Store(h.u)
	t.Cleanup(func() {
		active.Store(nil)
		check = oldCheck
	})
	r, err := check(context.Background())
	if err != nil || r == nil || r.version != "2.0.0" || !r.force {
		t.Fatalf("checkRelease = %+v, %v", r, err)
	}
	for _, want := range []string{"current_version=1.0.0", "channel=beta", "os=macos", "architecture=arm64", "locale=en-US", "installation_id="} {
		if !strings.Contains(query, want) {
			t.Errorf("query %q lacks %q", query, want)
		}
	}
	st := h.saved()
	if len(st.InstallationID) != 36 {
		t.Errorf("saved installation ID = %q", st.InstallationID)
	}
	if !strings.Contains(query, "installation_id="+st.InstallationID) {
		t.Errorf("query %q lacks the saved installation ID %q", query, st.InstallationID)
	}
}

// A release with only a universal artifact of the platform installs on
// every architecture of it; an exact artifact is preferred.
func TestDistributionUniversalArtifact(t *testing.T) {
	d := distribution{baseURL: "https://example.invalid", product: "prod-1", channel: "stable", platform: "macos", architecture: "arm64"}
	universal := apiArtifact{ID: "art-universal", Platform: "macos", Architecture: "universal", DownloadURL: "/artifacts/u/download", Size: 4, SHA256: strings.Repeat("a", 64)}
	exact := apiArtifact{ID: "art-arm64", Platform: "macos", Architecture: "arm64", DownloadURL: "/artifacts/a/download", Size: 4, SHA256: strings.Repeat("b", 64)}
	rel := &apiRelease{Version: "2.0.0", Artifacts: []apiArtifact{universal}}
	art, err := pickArtifact(rel, d)
	if err != nil || art == nil || art.ID != "art-universal" {
		t.Fatalf("pickArtifact = %+v, %v", art, err)
	}
	rel.Artifacts = []apiArtifact{universal, exact}
	art, err = pickArtifact(rel, d)
	if err != nil || art == nil || art.ID != "art-arm64" {
		t.Fatalf("pickArtifact = %+v, %v; want the exact architecture", art, err)
	}
	d.architecture = "amd64"
	rel.Artifacts = []apiArtifact{exact}
	if _, err := pickArtifact(rel, d); err == nil {
		t.Error("an arm64 artifact served amd64")
	}
}

func TestDistributionUpToDate(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		io.WriteString(w, `{"update_available":false,"current_version":"1.0.0","release":null}`)
	}))
	defer srv.Close()
	d := distribution{baseURL: srv.URL, product: "prod-1", channel: "stable", platform: "macos", architecture: "arm64"}
	r, err := d.check(context.Background(), "1.0.0", "", "")
	if err != nil || r != nil {
		t.Fatalf("check = %+v, %v; want no update", r, err)
	}
}

func TestDistributionCheckErrors(t *testing.T) {
	sum := sha256.Sum256([]byte("data"))
	digest := hex.EncodeToString(sum[:])
	mk := func(body string, status int) *httptest.Server {
		return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(status)
			io.WriteString(w, body)
		}))
	}
	for _, tc := range []struct {
		name string
		body string
		code int
		want string
	}{
		{"not found", `{"code":"NOT_FOUND","message":"product not found"}`, http.StatusNotFound, "404"},
		{"invalid JSON", `not json`, http.StatusOK, "checking for updates"},
		{"no release", `{"update_available":true,"release":null}`, http.StatusOK, "without a release"},
		{"no artifact", `{"update_available":true,"release":{"version":"2.0.0","artifacts":[]}}`, http.StatusOK, "no downloadable artifact"},
		{"expired artifact", fmt.Sprintf(`{"update_available":true,"release":{"version":"2.0.0","artifacts":[{"platform":"macos","architecture":"arm64","download_url":"/x","size":4,"sha256":%q,"expired":true}]}}`, digest), http.StatusOK, "no downloadable artifact"},
		{"no digest", `{"update_available":true,"release":{"version":"2.0.0","artifacts":[{"platform":"macos","architecture":"arm64","download_url":"/x","size":4}]}}`, http.StatusOK, "sha256"},
		{"no size", fmt.Sprintf(`{"update_available":true,"release":{"version":"2.0.0","artifacts":[{"platform":"macos","architecture":"arm64","download_url":"/x","sha256":%q}]}}`, digest), http.StatusOK, "no size"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv := mk(tc.body, tc.code)
			defer srv.Close()
			d := distribution{baseURL: srv.URL, product: "prod-1", channel: "stable", platform: "macos", architecture: "arm64"}
			r, err := d.check(context.Background(), "1.0.0", "", "")
			if err == nil || r != nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("check = %+v, %v; want error containing %q", r, err, tc.want)
			}
		})
	}
}

func TestResolveDownloadURL(t *testing.T) {
	for _, tc := range []struct {
		base, download, want string
	}{
		{"https://api.solian.app/express", "/artifacts/1/download", "https://api.solian.app/express/artifacts/1/download"},
		{"https://api.solian.app/express/", "artifacts/1/download", "https://api.solian.app/express/artifacts/1/download"},
		{"https://api.solian.app/express", "https://cdn.example/a", "https://cdn.example/a"},
	} {
		got, err := resolveDownloadURL(tc.base, tc.download)
		if err != nil || got != tc.want {
			t.Errorf("resolveDownloadURL(%q, %q) = %q, %v; want %q", tc.base, tc.download, got, err, tc.want)
		}
	}
	if _, err := resolveDownloadURL("https://api.solian.app/express", "//cdn.example/a"); err == nil {
		t.Error("a protocol-relative URL was accepted")
	}
}

func TestPickText(t *testing.T) {
	texts := map[string]string{"en-US": "English", "zh-CN": "简体", "zh-TW": "繁體"}
	for locale, want := range map[string]string{
		"zh-CN":      "简体",
		"zh-Hans":    "简体",
		"zh-TW":      "繁體",
		"zh-Hant":    "繁體",
		"zh-Hans-HK": "简体", // a different region of the same script
		"en-GB":      "English",
		"fr":         "",
		"zh-Hant-CN": "繁體",
	} {
		if got := pickText(texts, locale, ""); got != want {
			t.Errorf("pickText(%q) = %q, want %q", locale, got, want)
		}
	}
	if got := pickText(nil, "en-US", "fallback"); got != "fallback" {
		t.Errorf("fallback = %q", got)
	}
}

func TestCheckOptions(t *testing.T) {
	good := Options{BaseURL: "https://api.solian.app/express/", Product: "prod-1"}
	u := newManager(good, nil)
	if err := checkOptions(u.opts); err != nil {
		t.Errorf("checkOptions(%+v) = %v", good, err)
	}
	if u.opts.BaseURL != "https://api.solian.app/express" {
		t.Errorf("BaseURL = %q, want the trailing slash trimmed", u.opts.BaseURL)
	}
	if err := checkOptions(newManager(Options{BaseURL: "http://127.0.0.1:8080", Product: "p"}, nil).opts); err != nil {
		t.Errorf("loopback HTTP: %v", err)
	}
	for name, opts := range map[string]Options{
		"no product": {BaseURL: "https://api.solian.app/express"},
		"no baseURL": {Product: "prod-1"},
		"plain HTTP": {BaseURL: "http://example.com", Product: "prod-1"},
		"query":      {BaseURL: "https://example.com?x=1", Product: "prod-1"},
	} {
		if err := checkOptions(newManager(opts, nil).opts); err == nil {
			t.Errorf("%s: accepted %+v", name, opts)
		}
	}
}
