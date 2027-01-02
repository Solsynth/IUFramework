package main

import (
	"bytes"
	"cmp"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"maps"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"
)

// Solsynth Express distribution: `iuf publish -platform express` uploads
// the update archives iuf build wrote to a product's release, checked by
// their SHA-256 and attached for their platform and architecture, and
// optionally publishes the release. It talks to the Express marketplace
// API with a product upload key.
//
// The names of the environment variables are those of the fleet's workflows:
// DISTRIBUTION_API_BASE_URL, DISTRIBUTION_PRODUCT_ID and
// DISTRIBUTION_UPLOAD_KEY.

const (
	distributionBaseEnv    = "DISTRIBUTION_API_BASE_URL"
	distributionProductEnv = "DISTRIBUTION_PRODUCT_ID"
	distributionUploadKey  = "DISTRIBUTION_UPLOAD_KEY"
)

// expressArchive is an update archive of a build and the Express artifact
// target its name gives.
type expressArchive struct {
	path         string
	platform     string
	architecture string
}

// expressClient calls the marketplace API of one product.
type expressClient struct {
	baseURL, product string
	http             *http.Client
}

// expressUpload is the response of the upload-url endpoint.
type expressUpload struct {
	ObjectKey string `json:"object_key"`
	UploadURL string `json:"upload_url"`
	ReleaseID string `json:"release_id"`
	Version   string `json:"version"`
}

// expressRelease is what the release endpoints return: enough to name the
// release attached to and published.
type expressRelease struct {
	ID      string `json:"id"`
	Version string `json:"version"`
	Status  string `json:"status"`
}

// publishExpress uploads the update archives of c.Version to a Solsynth
// Express product's release, and publishes it when publish is set or the
// channel is "rolling".
func publishExpress(c *Config, file, baseURL, product, channel string, publish bool) error {
	var settings *Express
	if c.Updates != nil {
		settings = c.Updates.Express
	}
	baseURL = cmp.Or(
		strings.TrimSpace(baseURL),
		strings.TrimSpace(os.Getenv(distributionBaseEnv)),
		strings.TrimSpace(os.Getenv("DISTRIBUTION_API_URL")),
		strings.TrimSpace(os.Getenv("DISTRIBUTION_BASE_URL")),
		strings.TrimSpace(os.Getenv("SOL_SYNTH_EXPRESS_URL")),
	)
	if baseURL == "" && settings != nil {
		baseURL = strings.TrimSpace(settings.BaseURL)
	}
	baseURL = strings.TrimRight(baseURL, "/")
	if baseURL == "" {
		return fmt.Errorf("publishing to Solsynth Express needs the API base URL: set %s, pass -base-url or set updates.express.baseUrl", distributionBaseEnv)
	}
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") || u.RawQuery != "" || u.Fragment != "" {
		return fmt.Errorf("%s %q is not an absolute http(s) URL without query or fragment", distributionBaseEnv, baseURL)
	}

	product = cmp.Or(strings.TrimSpace(product), strings.TrimSpace(os.Getenv(distributionProductEnv)))
	if product == "" && settings != nil {
		product = strings.TrimSpace(settings.Product)
	}
	if product == "" {
		return fmt.Errorf("publishing to Solsynth Express needs the product ID: set %s, pass -product or set updates.express.product", distributionProductEnv)
	}
	channel = cmp.Or(strings.TrimSpace(channel), settings.channel(), "stable")
	if strings.ContainsAny(channel, " \t\r\n/") {
		return fmt.Errorf("-channel %q is not a channel name", channel)
	}

	uploadKey := strings.TrimSpace(os.Getenv(distributionUploadKey))
	accountToken := cmp.Or(strings.TrimSpace(os.Getenv("DISTRIBUTION_TOKEN")), strings.TrimSpace(os.Getenv("SPHERE_ACCESS_TOKEN")))
	uploadToken := cmp.Or(uploadKey, accountToken)
	publishToken := cmp.Or(accountToken, uploadKey)

	archives, err := expressArchives(c, file)
	if err != nil {
		return err
	}
	if len(archives) == 0 && !publish {
		return fmt.Errorf("no update archive of %s %s in %s: run iuf build first, with updates in %s, or pass -file", c.Name, c.Version, c.path(c.Out), c.configName())
	}
	if len(archives) > 0 && uploadToken == "" {
		return fmt.Errorf("publishing to Solsynth Express needs a product upload key: set %s", distributionUploadKey)
	}
	publishRelease := publish || channel == "rolling"
	if publishRelease && publishToken == "" {
		return fmt.Errorf("publishing a release on Solsynth Express needs a token: set %s, DISTRIBUTION_TOKEN or SPHERE_ACCESS_TOKEN", distributionUploadKey)
	}

	client := &expressClient{baseURL: baseURL, product: product, http: &http.Client{Timeout: 30 * time.Minute}}
	ctx := context.Background()
	release := ""
	for _, archive := range archives {
		ref, err := client.uploadArchive(ctx, uploadToken, c.Version, channel, archive)
		if err != nil {
			return err
		}
		release = ref
	}
	if publishRelease {
		if release == "" {
			release = c.Version
		}
		if err := client.publish(ctx, publishToken, release); err != nil {
			return err
		}
		logf("Published %s %s on Solsynth Express (%s)", c.Name, c.Version, channel)
		return nil
	}
	logf("Uploaded %d update archive(s) of %s %s to Solsynth Express; publish the release in the console, or with iuf publish -platform express -publish", len(archives), c.Name, c.Version)
	return nil
}

// expressArchives returns the update archives of c.Version that iuf build
// wrote under the output directory: <slug>-<version>-<goos>-<goarch>.tar.gz.
// With file, it is that one archive.
func expressArchives(c *Config, file string) ([]expressArchive, error) {
	prefix := c.slug() + "-" + c.Version + "-"
	parse := func(path string) (expressArchive, bool) {
		name := filepath.Base(path)
		rest, ok := strings.CutPrefix(name, prefix)
		if !ok {
			return expressArchive{}, false
		}
		target, ok := strings.CutSuffix(rest, ".tar.gz")
		if !ok {
			return expressArchive{}, false
		}
		platform, architecture, ok := expressTarget(target)
		if !ok {
			return expressArchive{}, false
		}
		return expressArchive{path: path, platform: platform, architecture: architecture}, true
	}
	if file != "" {
		path := file
		if !filepath.IsAbs(path) {
			if wd, err := os.Getwd(); err == nil {
				path = filepath.Join(wd, path)
			}
		}
		a, ok := parse(path)
		if !ok {
			return nil, fmt.Errorf("%s is not the update archive of %s %s: it must be named %s-%s-<goos>-<goarch>.tar.gz", file, c.Name, c.Version, c.slug(), c.Version)
		}
		info, err := os.Stat(path)
		if err != nil {
			return nil, err
		}
		if info.IsDir() {
			return nil, fmt.Errorf("%s is a directory", file)
		}
		return []expressArchive{a}, nil
	}
	out := c.path(c.Out)
	var archives []expressArchive
	seen := map[string]string{}
	err := filepath.WalkDir(out, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		a, ok := parse(path)
		if !ok {
			return nil
		}
		target := a.platform + "/" + a.architecture
		if earlier, dup := seen[target]; dup {
			return fmt.Errorf("two update archives for %s: %s and %s", target, earlier, path)
		}
		seen[target] = path
		archives = append(archives, a)
		return nil
	})
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	slices.SortFunc(archives, func(a, b expressArchive) int {
		return cmp.Or(strings.Compare(a.platform, b.platform), strings.Compare(a.architecture, b.architecture))
	})
	return archives, nil
}

// expressTarget maps the target of iuf build, as darwin-arm64, to the
// platform and architecture of a Solsynth Express artifact: macos, and the
// Go architecture the build names.
func expressTarget(target string) (platform, architecture string, ok bool) {
	goos, goarch, ok := strings.Cut(target, "-")
	if !ok || goos == "" || goarch == "" || strings.Contains(goarch, "-") {
		return "", "", false
	}
	switch goos {
	case "darwin":
		platform = "macos"
	case "windows", "linux":
		platform = goos
	default:
		return "", "", false
	}
	return platform, goarch, true
}

// uploadArchive uploads a to the release of version and channel, and
// returns the release's ID.
func (c *expressClient) uploadArchive(ctx context.Context, token, version, channel string, a expressArchive) (string, error) {
	name := filepath.Base(a.path)
	file, err := os.Open(a.path)
	if err != nil {
		return "", err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	if !info.Mode().IsRegular() {
		return "", fmt.Errorf("%s is not a file", a.path)
	}
	sum := sha256.New()
	if _, err := io.Copy(sum, file); err != nil {
		return "", err
	}
	digest := hex.EncodeToString(sum.Sum(nil))
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", err
	}

	t := con.start("Uploading " + name + " to Solsynth Express")
	t.set(sizeOf(a.path))
	const mimeType = "application/gzip"
	var up expressUpload
	err = c.callJSON(ctx, "preparing the upload of "+name, http.MethodPost,
		"/products/"+url.PathEscape(c.product)+"/artifacts/upload-url", token,
		map[string]any{"file_name": name, "mime_type": mimeType, "sha256": digest, "channel": channel, "version": version}, &up)
	if err == nil && (up.UploadURL == "" || up.ObjectKey == "") {
		err = errors.New("Solsynth Express: preparing the upload gave no upload URL or object key")
	}
	if err == nil {
		err = c.putArtifact(ctx, up.UploadURL, mimeType, digest, file, info.Size())
	}
	releaseRef := cmp.Or(up.ReleaseID, version)
	var rel expressRelease
	if err == nil {
		err = c.callJSON(ctx, "attaching "+name+" to release "+releaseRef, http.MethodPost,
			"/products/"+url.PathEscape(c.product)+"/releases/"+url.PathEscape(releaseRef)+"/artifacts", token,
			map[string]any{"object_key": up.ObjectKey, "platform": a.platform, "architecture": a.architecture}, &rel)
	}
	if err != nil {
		t.fail()
		return "", err
	}
	ref := cmp.Or(rel.ID, up.ReleaseID, version)
	t.done("Uploaded " + name + " (" + a.platform + "/" + a.architecture + ") to release " + cmp.Or(rel.Version, up.Version, version))
	return ref, nil
}

// putArtifact PUTs the archive to its presigned upload URL, with the
// headers the preparation named.
func (c *expressClient) putArtifact(ctx context.Context, uploadURL, mimeType, digest string, file io.Reader, size int64) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodPut, uploadURL, file)
	if err != nil {
		return err
	}
	req.ContentLength = size
	req.Header.Set("Content-Type", mimeType)
	req.Header.Set("x-amz-meta-sha256", digest)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("uploading the artifact: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return expressResponseError("uploading the artifact", resp)
	}
	_, err = io.Copy(io.Discard, resp.Body)
	return err
}

// publish publishes a release of the product, by its ID or version.
func (c *expressClient) publish(ctx context.Context, token, release string) error {
	var rel expressRelease
	err := c.callJSON(ctx, "publishing release "+release, http.MethodPost,
		"/products/"+url.PathEscape(c.product)+"/releases/"+url.PathEscape(release)+"/publish", token, nil, &rel)
	if err != nil {
		return err
	}
	if rel.Status != "" && rel.Status != "published" {
		return fmt.Errorf("Solsynth Express: release %s is %s after publishing", release, rel.Status)
	}
	return nil
}

// callJSON makes a request of the API with a JSON body, if in is not nil,
// and decodes its answer into out, if not nil.
func (c *expressClient) callJSON(ctx context.Context, action, method, path, token string, in, out any) error {
	var body io.Reader
	var size int64
	header := http.Header{}
	if in != nil {
		data, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body, size = bytes.NewReader(data), int64(len(data))
		header.Set("Content-Type", "application/json")
	}
	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, body)
	if err != nil {
		return err
	}
	req.ContentLength = size
	req.Header.Set("User-Agent", "iuf/"+version)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	maps.Copy(req.Header, header)
	resp, err := c.http.Do(req)
	if err != nil {
		return fmt.Errorf("%s: %w", action, err)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode > 299 {
		return expressResponseError(action, resp)
	}
	if out == nil {
		_, err = io.Copy(io.Discard, resp.Body)
		return err
	}
	if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
		return fmt.Errorf("%s: reading the response: %w", action, err)
	}
	return nil
}

// expressResponseError describes a failed API response, with the message
// of the API when it has one.
func expressResponseError(action string, resp *http.Response) error {
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<10))
	msg := ""
	var api struct {
		Code    string              `json:"code"`
		Message string              `json:"message"`
		Errors  map[string][]string `json:"errors"`
	}
	if json.Unmarshal(data, &api) == nil && api.Message != "" {
		msg = api.Message
		if api.Code != "" {
			msg = api.Code + ": " + msg
		}
		for _, field := range slices.Sorted(maps.Keys(api.Errors)) {
			for _, text := range api.Errors[field] {
				msg += "; " + field + ": " + text
			}
		}
	} else if text := strings.TrimSpace(string(data)); text != "" {
		msg = text
	}
	if msg == "" {
		return fmt.Errorf("%s: Solsynth Express returned %s", action, resp.Status)
	}
	return fmt.Errorf("%s: Solsynth Express returned %s: %s", action, resp.Status, msg)
}
