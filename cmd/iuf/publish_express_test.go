package main

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// fakeDistribution is a Solsynth Express API for one product, recording
// what the client sends. Requests are synchronous, one at a time.
type fakeDistribution struct {
	t         *testing.T
	product   string
	uploads   []fakeUpload
	attached  []fakeAttached
	auth      []string // the Authorization of each API call
	published []string
	fail      int // status to answer every API call with, when set
}

type fakeUpload struct {
	file, sha256, channel, version, uploadAuth string
}

type fakeAttached struct {
	release, objectKey, platform, architecture string
}

func (f *fakeDistribution) start(t *testing.T) *httptest.Server {
	t.Helper()
	f.t = t
	f.product = "prod-1"
	srv := httptest.NewServer(http.HandlerFunc(f.serve))
	t.Cleanup(srv.Close)
	return srv
}

func (f *fakeDistribution) serve(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodPut && strings.HasPrefix(r.URL.Path, "/upload/") {
		name := strings.TrimPrefix(r.URL.Path, "/upload/")
		body, _ := io.ReadAll(r.Body)
		sum := sha256.Sum256(body)
		var want string
		for _, up := range f.uploads {
			if up.file == name {
				want = up.sha256
				break
			}
		}
		if want == "" || hex.EncodeToString(sum[:]) != want {
			http.Error(w, "digest mismatch", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(r.Header.Get("x-amz-meta-sha256")) != want {
			http.Error(w, "missing or wrong x-amz-meta-sha256", http.StatusBadRequest)
			return
		}
		if strings.TrimSpace(r.Header.Get("Content-Type")) != "application/gzip" {
			http.Error(w, "wrong Content-Type: "+r.Header.Get("Content-Type"), http.StatusBadRequest)
			return
		}
		if r.Header.Get("Authorization") != "" {
			http.Error(w, "the presigned URL got an Authorization header", http.StatusBadRequest)
			return
		}
		for i := range f.uploads {
			if f.uploads[i].file == name {
				f.uploads[i].uploadAuth = "presigned"
				break
			}
		}
		w.WriteHeader(http.StatusOK)
		return
	}
	base := "/api/products/" + f.product
	if f.fail != 0 {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(f.fail)
		io.WriteString(w, `{"code":"FORBIDDEN","message":"no access to this product"}`)
		return
	}
	f.auth = append(f.auth, r.Header.Get("Authorization"))
	switch {
	case r.Method == http.MethodPost && r.URL.Path == base+"/artifacts/upload-url":
		var in struct {
			FileName string `json:"file_name"`
			MimeType string `json:"mime_type"`
			SHA256   string `json:"sha256"`
			Channel  string `json:"channel"`
			Version  string `json:"version"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			f.t.Errorf("upload-url: %v", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if in.MimeType != "application/gzip" {
			f.t.Errorf("upload-url mime_type = %q", in.MimeType)
		}
		f.uploads = append(f.uploads, fakeUpload{file: in.FileName, sha256: in.SHA256, channel: in.Channel, version: in.Version})
		json.NewEncoder(w).Encode(map[string]any{
			"object_key": "artifacts/" + f.product + "/" + in.FileName,
			"upload_url": "http://" + r.Host + "/upload/" + in.FileName,
			"release_id": "rel-1",
			"version":    in.Version,
		})
	case r.Method == http.MethodPost && r.URL.Path == base+"/releases/rel-1/artifacts":
		var in struct {
			ObjectKey    string `json:"object_key"`
			Platform     string `json:"platform"`
			Architecture string `json:"architecture"`
		}
		if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
			f.t.Errorf("attach: %v", err)
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		f.attached = append(f.attached, fakeAttached{release: "rel-1", objectKey: in.ObjectKey, platform: in.Platform, architecture: in.Architecture})
		json.NewEncoder(w).Encode(map[string]any{"id": "rel-1", "version": "1.2.0", "status": "draft"})
	case r.Method == http.MethodPost && strings.HasPrefix(r.URL.Path, base+"/releases/") && strings.HasSuffix(r.URL.Path, "/publish"):
		release := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, base+"/releases/"), "/publish")
		f.published = append(f.published, release)
		json.NewEncoder(w).Encode(map[string]any{"id": "rel-1", "version": "1.2.0", "status": "published"})
	default:
		f.t.Errorf("%s %s: unexpected request", r.Method, r.URL.Path)
		http.NotFound(w, r)
	}
}

func newExpressTestConfig(t *testing.T, baseURL string) *Config {
	t.Helper()
	dir := t.TempDir()
	c := &Config{
		Name: "Demo", Slug: "demo", Version: "1.2.0", Out: "build",
		root: dir,
		Updates: &Updates{
			PublicKey: "unused-by-express-tests",
			Express:   &Express{BaseURL: baseURL, Product: "prod-1", Channel: "beta"},
		},
	}
	for _, target := range []string{"linux-amd64", "darwin-universal"} {
		dir := filepath.Join(c.path("build"), target)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
		name := fmt.Sprintf("demo-1.2.0-%s.tar.gz", target)
		if err := os.WriteFile(filepath.Join(dir, name), []byte("archive of "+target), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return c
}

func TestPublishExpress(t *testing.T) {
	f := &fakeDistribution{}
	srv := f.start(t)
	c := newExpressTestConfig(t, srv.URL+"/api")
	t.Setenv("DISTRIBUTION_UPLOAD_KEY", "upload-key")
	t.Setenv("DISTRIBUTION_TOKEN", "publish-token")
	if err := publishExpress(c, "", "", "", "", true); err != nil {
		t.Fatal(err)
	}
	if len(f.uploads) != 2 {
		t.Fatalf("uploaded %d files, want 2: %+v", len(f.uploads), f.uploads)
	}
	if len(f.attached) != 2 {
		t.Fatalf("attached %d artifacts, want 2: %+v", len(f.attached), f.attached)
	}
	var targets []string
	for _, a := range f.attached {
		if a.objectKey != "artifacts/prod-1/"+filepath.Base(a.objectKey) {
			t.Errorf("object key %q is not under the product's artifacts", a.objectKey)
		}
		targets = append(targets, a.platform+"/"+a.architecture)
	}
	if !slices.Equal(targets, []string{"linux/amd64", "macos/universal"}) {
		t.Errorf("targets = %v", targets)
	}
	for _, up := range f.uploads {
		if up.channel != "beta" || up.version != "1.2.0" || len(up.sha256) != 64 || up.uploadAuth != "presigned" {
			t.Errorf("upload = %+v", up)
		}
	}
	if !slices.Equal(f.published, []string{"rel-1"}) {
		t.Errorf("published = %v", f.published)
	}
	// Every API call was authenticated: uploads with the upload key and
	// publish with the account token when both are set.
	if len(f.auth) != 5 {
		t.Errorf("auth headers = %v, want 5 calls", f.auth)
	}
	for i, auth := range f.auth {
		want := "Bearer upload-key"
		if i >= 4 {
			want = "Bearer publish-token"
		}
		if auth != want {
			t.Errorf("call %d Authorization = %q, want %q", i, auth, want)
		}
	}
}

// runPublish -platform express loads the configuration and publishes the
// build's archives with the version -version sets.
func TestRunPublishExpress(t *testing.T) {
	f := &fakeDistribution{}
	srv := f.start(t)
	dir := t.TempDir()
	config := `{"name":"Demo","slug":"demo","version":"1.2.0","out":"build","updates":{"publicKey":"` +
		base64.StdEncoding.EncodeToString(make([]byte, 32)) +
		`","express":{"baseUrl":"` + srv.URL + `/api","product":"prod-1"}}}`
	if err := os.WriteFile(filepath.Join(dir, "iuf.json"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	archiveDir := filepath.Join(dir, "build", "linux-amd64")
	if err := os.MkdirAll(archiveDir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(archiveDir, "demo-1.2.0-linux-amd64.tar.gz"), []byte("archive"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("DISTRIBUTION_UPLOAD_KEY", "upload-key")
	t.Setenv("DISTRIBUTION_TOKEN", "")
	if err := runPublish([]string{"-platform", "express", "-version", "v1.2.0", "-channel", "stable", dir}); err != nil {
		t.Fatal(err)
	}
	if len(f.uploads) != 1 || f.uploads[0].channel != "stable" || f.uploads[0].version != "1.2.0" {
		t.Errorf("uploads = %+v", f.uploads)
	}
	if len(f.attached) != 1 || f.attached[0].platform != "linux" || f.attached[0].architecture != "amd64" {
		t.Errorf("attached = %+v", f.attached)
	}
	if len(f.published) != 0 {
		t.Errorf("published = %v without -publish", f.published)
	}
}

func TestPublishExpressDraftAndPublishOnly(t *testing.T) {
	f := &fakeDistribution{}
	srv := f.start(t)
	c := newExpressTestConfig(t, srv.URL+"/api")
	t.Setenv("DISTRIBUTION_UPLOAD_KEY", "upload-key")
	t.Setenv("DISTRIBUTION_TOKEN", "")
	// Without -publish the release stays a draft, published with the
	// upload key if asked.
	if err := publishExpress(c, "", "", "", "", false); err != nil {
		t.Fatal(err)
	}
	if len(f.published) != 0 {
		t.Errorf("published = %v without -publish", f.published)
	}
	if len(f.uploads) != 2 {
		t.Errorf("uploads = %d, want 2", len(f.uploads))
	}

	// With no archives and -publish, the release of this version is
	// published by itself.
	f2 := &fakeDistribution{}
	srv2 := f2.start(t)
	t.Setenv("DISTRIBUTION_TOKEN", "publish-token")
	empty := &Config{Name: "Demo", Slug: "demo", Version: "1.2.0", Out: "build", root: t.TempDir()}
	if err := publishExpress(empty, "", srv2.URL+"/api", "prod-1", "beta", true); err != nil {
		t.Fatal(err)
	}
	if len(f2.uploads) != 0 || len(f2.attached) != 0 {
		t.Errorf("uploaded %d, attached %d, want none", len(f2.uploads), len(f2.attached))
	}
	if !slices.Equal(f2.published, []string{"1.2.0"}) {
		t.Errorf("published = %v, want version", f2.published)
	}
	if len(f2.auth) != 1 || f2.auth[0] != "Bearer publish-token" {
		t.Errorf("publish auth = %v", f2.auth)
	}
}

func TestPublishExpressRollingPublishes(t *testing.T) {
	f := &fakeDistribution{}
	srv := f.start(t)
	c := newExpressTestConfig(t, srv.URL+"/api")
	t.Setenv("DISTRIBUTION_UPLOAD_KEY", "upload-key")
	t.Setenv("DISTRIBUTION_TOKEN", "")
	if err := publishExpress(c, "", "", "", "rolling", false); err != nil {
		t.Fatal(err)
	}
	if len(f.published) != 1 {
		t.Errorf("rolling channel published %v, want the release", f.published)
	}
	if len(f.uploads) != 2 || f.uploads[0].channel != "rolling" {
		t.Errorf("uploads = %+v", f.uploads)
	}
}

func TestPublishExpressErrors(t *testing.T) {
	f := &fakeDistribution{fail: http.StatusForbidden}
	srv := f.start(t)
	c := newExpressTestConfig(t, srv.URL+"/api")
	t.Setenv("DISTRIBUTION_UPLOAD_KEY", "upload-key")
	err := publishExpress(c, "", "", "", "", false)
	if err == nil || !strings.Contains(err.Error(), "FORBIDDEN") || !strings.Contains(err.Error(), "no access to this product") {
		t.Errorf("API error = %v", err)
	}
	t.Setenv("DISTRIBUTION_UPLOAD_KEY", "")
	if err := publishExpress(c, "", "", "", "", false); err == nil || !strings.Contains(err.Error(), "DISTRIBUTION_UPLOAD_KEY") {
		t.Errorf("missing upload key = %v", err)
	}
	// A configuration with no archives and no -publish has nothing to do.
	t.Setenv("DISTRIBUTION_UPLOAD_KEY", "upload-key")
	empty := &Config{Name: "Demo", Slug: "demo", Version: "1.2.0", Out: "build", root: t.TempDir()}
	if err := publishExpress(empty, "", srv.URL+"/api", "prod-1", "", false); err == nil || !strings.Contains(err.Error(), "no update archive") {
		t.Errorf("no archives = %v", err)
	}
}

func TestExpressArchives(t *testing.T) {
	dir := t.TempDir()
	c := &Config{Name: "Demo", Slug: "demo", Version: "1.2.0", Out: "build", root: dir}
	for _, name := range []string{
		"build/linux-amd64/demo-1.2.0-linux-amd64.tar.gz",
		"build/darwin-universal/demo-1.2.0-darwin-universal.tar.gz",
		"build/windows-arm64/demo-1.2.0-windows-arm64.tar.gz",
		"build/linux-amd64/demo-1.2.0-linux-amd64.delta",
		"build/linux-amd64/demo-1.1.0-linux-amd64.tar.gz",
		"build/linux-amd64/other-1.2.0-linux-amd64.tar.gz",
	} {
		p := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	archives, err := expressArchives(c, "")
	if err != nil {
		t.Fatal(err)
	}
	var got []string
	for _, a := range archives {
		got = append(got, fmt.Sprintf("%s:%s/%s", filepath.Base(a.path), a.platform, a.architecture))
	}
	want := []string{
		"demo-1.2.0-linux-amd64.tar.gz:linux/amd64",
		"demo-1.2.0-darwin-universal.tar.gz:macos/universal",
		"demo-1.2.0-windows-arm64.tar.gz:windows/arm64",
	}
	slices.Sort(got)
	slices.Sort(want)
	if !slices.Equal(got, want) {
		t.Errorf("archives = %v, want %v", got, want)
	}
	// One archive named with -file.
	one, err := expressArchives(c, filepath.Join(dir, "build/linux-amd64/demo-1.2.0-linux-amd64.tar.gz"))
	if err != nil || len(one) != 1 || one[0].platform != "linux" || one[0].architecture != "amd64" {
		t.Errorf("with -file: %+v, %v", one, err)
	}
	if _, err := expressArchives(c, filepath.Join(dir, "build/linux-amd64/demo-1.2.0-linux-amd64.delta")); err == nil {
		t.Error("a .delta file was accepted as an archive")
	}
}

// A configuration with updates.express alone writes the signed archive
// and no feed manifest or delta updates.
func TestExpressOnlyBuildWritesArchiveWithoutManifest(t *testing.T) {
	dir := t.TempDir()
	pub, priv, _ := ed25519.GenerateKey(nil)
	t.Setenv("IUF_UPDATER_PRIVATE_KEY", base64.StdEncoding.EncodeToString(priv))
	c := &Config{
		Name: "Demo", Slug: "demo", Identifier: "com.example.demo", Version: "1.2.0",
		root: dir,
		Updates: &Updates{
			PublicKey: base64.StdEncoding.EncodeToString(pub),
			Express:   &Express{BaseURL: "https://api.solian.app/express", Product: "prod-1"},
		},
	}
	stage := filepath.Join(dir, "stage")
	if err := os.MkdirAll(stage, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(stage, "demo"), []byte("binary"), 0o755); err != nil {
		t.Fatal(err)
	}
	files, err := writeArchive(c, stage, "linux-amd64", []string{"demo"}, "")
	if err != nil {
		t.Fatal(err)
	}
	if len(files) != 1 || !strings.HasSuffix(files[0], "demo-1.2.0-linux-amd64.tar.gz") {
		t.Errorf("files = %v, want the archive alone", files)
	}
	if flags := updateFlags(c, "linux-amd64"); !strings.Contains(flags, "packageUpdateSelf=1") || strings.Contains(flags, "packageUpdateFeed=") {
		t.Errorf("updateFlags = %q", flags)
	}
}

func TestUpdatesExpressConfig(t *testing.T) {
	pub := base64.StdEncoding.EncodeToString(make([]byte, 32)) // any 32 bytes parse as an Ed25519 key
	c := &Config{
		Name: "Demo", Slug: "demo", Identifier: "com.example.demo", Version: "1.2.0",
		root: t.TempDir(),
		Updates: &Updates{
			PublicKey: pub,
			Express:   &Express{BaseURL: "https://api.solian.app/express", Product: "prod-1"},
		},
	}
	if err := c.validate(); err != nil {
		t.Errorf("express-only updates validate: %v", err)
	}
	if got := c.Updates.Express.channel(); got != "stable" {
		t.Errorf("default channel = %q, want stable", got)
	}
	for name, e := range map[string]*Express{
		"no baseUrl": {Product: "prod-1"},
		"no product": {BaseURL: "https://api.solian.app/express"},
		"bad URL":    {BaseURL: "ftp://example.com", Product: "prod-1"},
	} {
		if err := e.validate(); err == nil {
			t.Errorf("%s: accepted %+v", name, e)
		}
	}
}
