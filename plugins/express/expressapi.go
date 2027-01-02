package express

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"net"
	"net/url"
	"runtime"
	"slices"
	"strings"

	"src.solsynth.dev/islandui/iuf"
	"src.solsynth.dev/islandui/iuf/internal/updatehttp"
)

// maxResponse is the most of an update response that is read: a release
// with its artifacts and notes is far smaller.
const maxResponse = 1 << 20

// distribution is the Express distribution API of a product.
type distribution struct {
	baseURL      string
	product      string
	channel      string
	platform     string
	architecture string
}

// apiUpdate is the response of GET /products/{product_id}/update.
type apiUpdate struct {
	UpdateAvailable bool        `json:"update_available"`
	CurrentVersion  string      `json:"current_version"`
	Release         *apiRelease `json:"release"`
}

// apiRelease is a release of an update response: what the window shows and
// the artifacts of its targets.
type apiRelease struct {
	ID           string            `json:"id"`
	Version      string            `json:"version"`
	Title        string            `json:"title"`
	Titles       map[string]string `json:"titles,omitempty"`
	Notes        string            `json:"release_notes"`
	Descriptions map[string]string `json:"descriptions,omitempty"`
	ForceUpdate  bool              `json:"force_update"`
	Artifacts    []apiArtifact     `json:"artifacts"`
}

// apiArtifact is a release artifact of one platform and architecture.
type apiArtifact struct {
	ID           string `json:"id"`
	Platform     string `json:"platform"`
	Architecture string `json:"architecture"`
	FileName     string `json:"file_name"`
	DownloadURL  string `json:"download_url"`
	Size         int64  `json:"size"`
	SHA256       string `json:"sha256"`
	Expired      bool   `json:"expired"`
}

// check asks the distribution server for the release newer than current,
// with its artifact for the running target, and returns it, or nil when
// the app is up to date.
func (d distribution) check(ctx context.Context, current, installationID, locale string) (*release, error) {
	rel, art, err := d.resolve(ctx, current, installationID, locale)
	if err != nil || rel == nil {
		return nil, err
	}
	title := pickText(rel.Titles, locale, rel.Title)
	notes := pickText(rel.Descriptions, locale, rel.Notes)
	switch {
	case title != "" && notes != "":
		notes = "## " + title + "\n\n" + notes
	case notes == "":
		notes = title
	}
	archive, err := d.archiveOf(rel, art)
	if err != nil {
		return nil, fmt.Errorf("checking for updates: %w", err)
	}
	return &release{
		version: rel.Version,
		notes:   notes,
		force:   rel.ForceUpdate,
		install: func(ctx context.Context, progress func(downloaded, total int64)) error {
			return iuf.Updater.InstallArchive(ctx, archive, progress)
		},
	}, nil
}

// resolve asks GET {baseURL}/products/{product}/update for an update of
// the running app and returns the release with its artifact for the running
// target, or nil when the app is up to date.
func (d distribution) resolve(ctx context.Context, current, installationID, locale string) (*apiRelease, *apiArtifact, error) {
	if d.baseURL == "" || d.product == "" {
		return nil, nil, errors.New("checking for updates: the plugin has no BaseURL or Product")
	}
	u, err := url.Parse(d.baseURL + "/products/" + url.PathEscape(d.product) + "/update")
	if err != nil {
		return nil, nil, fmt.Errorf("checking for updates: %w", err)
	}
	q := u.Query()
	q.Set("current_version", current)
	q.Set("channel", d.channel)
	q.Set("os", d.platform)
	q.Set("architecture", d.architecture)
	if installationID != "" {
		q.Set("installation_id", installationID)
	}
	if locale != "" {
		q.Set("locale", locale)
	}
	u.RawQuery = q.Encode()
	body, err := updatehttp.Get(ctx, u.String())
	if err != nil {
		return nil, nil, fmt.Errorf("checking for updates: %w", err)
	}
	defer body.Close()
	data, err := io.ReadAll(io.LimitReader(body, maxResponse+1))
	if err != nil {
		return nil, nil, fmt.Errorf("checking for updates: %w", err)
	}
	if len(data) > maxResponse {
		return nil, nil, fmt.Errorf("checking for updates: the response is over %d bytes", maxResponse)
	}
	var resp apiUpdate
	if err := json.Unmarshal(data, &resp); err != nil {
		return nil, nil, fmt.Errorf("checking for updates: %w", err)
	}
	if !resp.UpdateAvailable {
		return nil, nil, nil
	}
	if resp.Release == nil || resp.Release.Version == "" {
		return nil, nil, errors.New("checking for updates: the server reported an update without a release")
	}
	art, err := pickArtifact(resp.Release, d)
	if err != nil {
		return nil, nil, err
	}
	if art.Size <= 0 {
		return nil, nil, fmt.Errorf("checking for updates: the %s/%s artifact of release %s has no size", d.platform, d.architecture, resp.Release.Version)
	}
	if digest, err := hex.DecodeString(strings.TrimSpace(art.SHA256)); err != nil || len(digest) != sha256.Size {
		return nil, nil, fmt.Errorf("checking for updates: the %s/%s artifact of release %s has no valid sha256", d.platform, d.architecture, resp.Release.Version)
	}
	return resp.Release, art, nil
}

// pickArtifact returns the release's artifact for the distribution's
// platform and architecture, or the platform's universal artifact when there
// is no exact one.
func pickArtifact(rel *apiRelease, d distribution) (*apiArtifact, error) {
	var art, universal *apiArtifact
	for i := range rel.Artifacts {
		a := &rel.Artifacts[i]
		if !strings.EqualFold(a.Platform, d.platform) || a.Expired || a.DownloadURL == "" {
			continue
		}
		if strings.EqualFold(a.Architecture, d.architecture) {
			art = a
			break
		}
		if strings.EqualFold(a.Architecture, "universal") && universal == nil {
			universal = a
		}
	}
	if art == nil {
		art = universal
	}
	if art == nil {
		return nil, fmt.Errorf("checking for updates: release %s has no downloadable artifact for %s/%s", rel.Version, d.platform, d.architecture)
	}
	return art, nil
}

// archiveOf returns the archive to install of a release's artifact.
func (d distribution) archiveOf(rel *apiRelease, art *apiArtifact) (iuf.Archive, error) {
	link, err := resolveDownloadURL(d.baseURL, art.DownloadURL)
	if err != nil {
		return iuf.Archive{}, err
	}
	return iuf.Archive{
		Version: rel.Version,
		Size:    art.Size,
		SHA256:  art.SHA256,
		Open: func(ctx context.Context) (io.ReadCloser, error) {
			return updatehttp.Get(ctx, link)
		},
	}, nil
}

// resolveDownloadURL returns the URL of an artifact's download_url: an
// absolute URL as it is, or a path of the distribution server (as the
// server gives when it has no public base URL) under baseURL.
func resolveDownloadURL(baseURL, downloadURL string) (string, error) {
	downloadURL = strings.TrimSpace(downloadURL)
	u, err := url.Parse(downloadURL)
	if err != nil {
		return "", fmt.Errorf("invalid download URL %q: %w", downloadURL, err)
	}
	if u.IsAbs() {
		return u.String(), nil
	}
	if u.Host != "" || strings.HasPrefix(downloadURL, "//") {
		return "", fmt.Errorf("invalid download URL %q", downloadURL)
	}
	return strings.TrimRight(baseURL, "/") + "/" + strings.TrimLeft(downloadURL, "/"), nil
}

// pickText returns the value of texts in the language of locale, or
// fallback: the value whose tag matches locale's language, script and region
// best, else one of the same language, else fallback.
func pickText(texts map[string]string, locale, fallback string) string {
	if len(texts) == 0 {
		return fallback
	}
	want := parseLangTag(locale)
	keys := make([]string, 0, len(texts))
	for key := range texts {
		keys = append(keys, key)
	}
	slices.Sort(keys)
	best, bestScore := "", 0
	for _, key := range keys {
		if score := matchLangTag(want, parseLangTag(key)); score > bestScore {
			best, bestScore = key, score
		}
	}
	if best == "" {
		return fallback
	}
	return texts[best]
}

// langTag is a parsed language tag.
type langTag struct {
	lang, script, region string
}

// parseLangTag parses a language tag or a POSIX locale such as
// "zh_CN.UTF-8", and gives Chinese without a script the script of its
// region: Simplified in CN and SG, Traditional in TW, HK and MO.
func parseLangTag(tag string) langTag {
	tag, _, _ = strings.Cut(tag, ".")
	tag, _, _ = strings.Cut(tag, "@")
	parts := strings.FieldsFunc(tag, func(r rune) bool { return r == '-' || r == '_' })
	if len(parts) == 0 {
		return langTag{}
	}
	t := langTag{lang: strings.ToLower(parts[0])}
	for _, p := range parts[1:] {
		switch {
		case len(p) == 4:
			t.script = strings.ToUpper(p[:1]) + strings.ToLower(p[1:])
		case len(p) == 2 || len(p) == 3 && p[0] >= '0' && p[0] <= '9':
			t.region = strings.ToUpper(p)
		}
	}
	if t.lang == "zh" && t.script == "" {
		t.script = "Hans"
		switch t.region {
		case "TW", "HK", "MO":
			t.script = "Hant"
		}
	}
	return t
}

// matchLangTag scores how well b's tag matches a's: 0 when their languages
// differ or their scripts do.
func matchLangTag(a, b langTag) int {
	if a.lang == "" || a.lang != b.lang {
		return 0
	}
	if a.script != "" && b.script != "" && a.script != b.script {
		return 0
	}
	score := 1
	if a.script != "" && a.script == b.script {
		score += 2
	}
	if a.region != "" && a.region == b.region {
		score += 4
	}
	return score
}

// checkOptions reports what the app must set for the plugin to work.
func checkOptions(opts Options) error {
	if opts.Product == "" {
		return errors.New("express: Options.Product is required: the ID of the app's product on the distribution server")
	}
	if opts.BaseURL == "" {
		return errors.New("express: Options.BaseURL is required: the base URL of the distribution API")
	}
	u, err := url.Parse(opts.BaseURL)
	if err != nil || u.Host == "" || u.RawQuery != "" || u.Fragment != "" ||
		(u.Scheme != "https" && !(u.Scheme == "http" && isLoopbackHost(u.Hostname()))) {
		return fmt.Errorf("express: Options.BaseURL %q must be an absolute HTTPS URL (or HTTP on the loopback interface) without query or fragment", opts.BaseURL)
	}
	return nil
}

// isLoopbackHost reports whether host names the local machine.
func isLoopbackHost(host string) bool {
	if strings.EqualFold(host, "localhost") {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// platformName is the release artifact platform of the running OS, as the
// Express CLI names the artifacts it uploads.
func platformName() string {
	switch runtime.GOOS {
	case "darwin":
		return "macos"
	default:
		return runtime.GOOS
	}
}

// architectureName is the release artifact architecture of the running CPU:
// the GOARCH that iuf build names its targets with, which iuf publish
// uploads.
func architectureName() string { return runtime.GOARCH }
