// Package oauth signs in with OAuth 2.0 Authorization Code + PKCE through the
// operating system's browser authentication session: ASWebAuthenticationSession
// (AuthenticationServices) on macOS and iOS. It never shows an embedded web
// view, and public clients keep no static client secret: the app is a public
// client that proves possession of the one-time PKCE verifier at the token
// endpoint.
package oauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"net/url"
	"strings"

	"src.solsynth.dev/islandui/iuf/native"
)

// Errors shared by the Go helpers and the native implementation.
var (
	// ErrCanceled is returned when the user dismisses the system sign-in
	// sheet.
	ErrCanceled = native.NewError("canceled")
	// ErrInvalidRequest is returned for a malformed authorization URL,
	// redirect URI, callback or state.
	ErrInvalidRequest = native.NewError("invalid_request")
	// ErrFailed is returned when the system cannot present the session or
	// the authorization server redirects without a code.
	ErrFailed = native.NewError("failed")
)

// Authenticator presents an authorization request in the system's browser
// authentication session. On macOS and iOS this is ASWebAuthenticationSession
// from AuthenticationServices; it never uses an embedded web view.
//
//iuf:native
//iuf:mainthread
type Authenticator interface {
	// Authenticate presents authURL in the system authentication session
	// and waits for the authorization server to redirect to callbackScheme
	// (for example "snya"), returning the complete callback URL. Dismissing
	// the sheet returns ErrCanceled; canceling ctx dismisses it too.
	Authenticate(ctx context.Context, authURL, callbackScheme string) (string, error)
}

// Config describes the public client's authorization request. No client
// secret is configured: native apps are public clients and use PKCE.
type Config struct {
	// AuthorizationEndpoint is the OP's authorization endpoint from OIDC
	// discovery.
	AuthorizationEndpoint string
	// ClientID is the public OAuth client identifier.
	ClientID string
	// RedirectURI is the custom-scheme redirect URI, such as
	// "snya://oauth/callback".
	RedirectURI string
	// Scopes are requested scopes.
	Scopes []string
}

// PKCE is one authorization attempt's one-time proof key and CSRF state.
type PKCE struct {
	// Verifier is the RFC 7636 code verifier, kept for the token exchange.
	Verifier string
	// Challenge is BASE64URL(SHA-256(Verifier)).
	Challenge string
	// State is compared with the callback's state parameter.
	State string
}

// Code is an authorization code and the PKCE material that redeems it.
type Code struct {
	// Value is the authorization code from the callback.
	Value string
	// Verifier is the PKCE verifier to send with the token request.
	Verifier string
	// RedirectURI is the redirect_uri used in the authorization request,
	// which the token request must repeat.
	RedirectURI string
}

// NewPKCE makes a fresh code verifier, S256 challenge and random state.
func NewPKCE() (PKCE, error) {
	verifier, err := randomToken(64)
	if err != nil {
		return PKCE{}, err
	}
	state, err := randomToken(32)
	if err != nil {
		return PKCE{}, err
	}
	sum := sha256.Sum256([]byte(verifier))
	return PKCE{
		Verifier:  verifier,
		Challenge: base64.RawURLEncoding.EncodeToString(sum[:]),
		State:     state,
	}, nil
}

func randomToken(n int) (string, error) {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return "", fmt.Errorf("oauth: random source: %w", err)
	}
	return base64.RawURLEncoding.EncodeToString(b), nil
}

// AuthorizationURL builds the Authorization Code + PKCE request URL for this
// attempt. It never adds a client secret.
func (p PKCE) AuthorizationURL(cfg Config) (string, error) {
	endpoint := strings.TrimSpace(cfg.AuthorizationEndpoint)
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Host == "" {
		return "", fmt.Errorf("%w: authorization endpoint must be an http(s) URL", ErrInvalidRequest)
	}
	if strings.TrimSpace(cfg.ClientID) == "" {
		return "", fmt.Errorf("%w: client id is required", ErrInvalidRequest)
	}
	if strings.TrimSpace(p.Challenge) == "" || strings.TrimSpace(p.State) == "" {
		return "", fmt.Errorf("%w: missing PKCE challenge or state", ErrInvalidRequest)
	}
	if _, err := CallbackScheme(cfg.RedirectURI); err != nil {
		return "", err
	}
	q := u.Query()
	q.Set("response_type", "code")
	q.Set("client_id", strings.TrimSpace(cfg.ClientID))
	q.Set("redirect_uri", cfg.RedirectURI)
	q.Set("code_challenge", p.Challenge)
	q.Set("code_challenge_method", "S256")
	q.Set("state", p.State)
	if scopes := cleanScopes(cfg.Scopes); len(scopes) > 0 {
		q.Set("scope", strings.Join(scopes, " "))
	} else {
		q.Del("scope")
	}
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func cleanScopes(scopes []string) []string {
	out := make([]string, 0, len(scopes))
	for _, s := range scopes {
		if s = strings.TrimSpace(s); s != "" {
			out = append(out, s)
		}
	}
	return out
}

// CallbackScheme returns the lower-case scheme of redirectURI, such as
// "snya" for "snya://oauth/callback".
func CallbackScheme(redirectURI string) (string, error) {
	raw := strings.TrimSpace(redirectURI)
	u, err := url.Parse(raw)
	if err != nil || u.Scheme == "" || raw == "" {
		return "", fmt.Errorf("%w: redirect URI needs a scheme", ErrInvalidRequest)
	}
	if u.Fragment != "" {
		return "", fmt.Errorf("%w: redirect URI must not carry a fragment", ErrInvalidRequest)
	}
	return strings.ToLower(u.Scheme), nil
}

// CallbackValues parses a callback URL returned by Authenticate, checking
// that it matches redirectURI, and returns its query values.
func CallbackValues(callbackURL, redirectURI string) (url.Values, error) {
	cb, err := url.Parse(strings.TrimSpace(callbackURL))
	if err != nil || cb.Scheme == "" {
		return nil, fmt.Errorf("%w: malformed callback URL", ErrInvalidRequest)
	}
	want, err := url.Parse(strings.TrimSpace(redirectURI))
	if err != nil || want.Scheme == "" {
		return nil, fmt.Errorf("%w: redirect URI needs a scheme", ErrInvalidRequest)
	}
	if !strings.EqualFold(cb.Scheme, want.Scheme) || !strings.EqualFold(cb.Host, want.Host) ||
		strings.TrimRight(cb.Path, "/") != strings.TrimRight(want.Path, "/") {
		return nil, fmt.Errorf("%w: callback does not match the redirect URI", ErrInvalidRequest)
	}
	return cb.Query(), nil
}

// Available reports whether the system authentication session is available
// on this platform and built into the app. It returns errors.ErrUnsupported on
// platforms without an implementation (anything except macOS and iOS).
func Available() error {
	_, err := NewAuthenticator()
	return err
}

// AuthorizeCode runs the browser step of Authorization Code + PKCE: it makes
// fresh PKCE material, presents the authorization request in
// ASWebAuthenticationSession, checks the returned state and returns the code
// and verifier for the token exchange. The caller redeems Code.Value at the
// token endpoint with Code.Verifier, Code.RedirectURI and the same client ID;
// no client secret is sent.
func AuthorizeCode(ctx context.Context, cfg Config) (Code, error) {
	return authorizeCode(ctx, cfg, NewAuthenticator)
}

func authorizeCode(ctx context.Context, cfg Config, newAuthenticator func() (Authenticator, error)) (Code, error) {
	scheme, err := CallbackScheme(cfg.RedirectURI)
	if err != nil {
		return Code{}, err
	}
	if scheme == "http" || scheme == "https" {
		return Code{}, fmt.Errorf("%w: the native session needs a custom callback scheme", ErrInvalidRequest)
	}
	p, err := NewPKCE()
	if err != nil {
		return Code{}, err
	}
	authURL, err := p.AuthorizationURL(cfg)
	if err != nil {
		return Code{}, err
	}
	a, err := newAuthenticator()
	if err != nil {
		return Code{}, err
	}
	callback, err := a.Authenticate(ctx, authURL, scheme)
	if err != nil {
		return Code{}, err
	}
	values, err := CallbackValues(callback, cfg.RedirectURI)
	if err != nil {
		return Code{}, err
	}
	if e := strings.TrimSpace(values.Get("error")); e != "" {
		if d := strings.TrimSpace(values.Get("error_description")); d != "" {
			return Code{}, errors.New(d)
		}
		return Code{}, errors.New(e)
	}
	if got := values.Get("state"); got != p.State {
		return Code{}, fmt.Errorf("%w: state mismatch", ErrInvalidRequest)
	}
	value := strings.TrimSpace(values.Get("code"))
	if value == "" {
		return Code{}, fmt.Errorf("%w: callback carried no authorization code", ErrFailed)
	}
	return Code{Value: value, Verifier: p.Verifier, RedirectURI: cfg.RedirectURI}, nil
}
