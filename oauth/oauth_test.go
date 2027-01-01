package oauth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/url"
	"strings"
	"testing"
)

func TestPKCEAuthorizationURL(t *testing.T) {
	p, err := NewPKCE()
	if err != nil {
		t.Fatal(err)
	}
	if len(p.Verifier) < 43 || len(p.Verifier) > 128 || strings.ContainsAny(p.Verifier, "+/=") {
		t.Fatalf("verifier %q is not base64url of RFC 7636 length", p.Verifier)
	}
	if len(p.State) < 32 {
		t.Fatalf("state %q is too short", p.State)
	}
	sum := sha256.Sum256([]byte(p.Verifier))
	if want := base64.RawURLEncoding.EncodeToString(sum[:]); p.Challenge != want {
		t.Errorf("challenge = %q, want S256 of verifier %q", p.Challenge, want)
	}
	raw, err := p.AuthorizationURL(Config{
		AuthorizationEndpoint: "https://api.example/oauth/authorize?prompt=login",
		ClientID:              "persona",
		RedirectURI:           "snya://oauth/callback",
		Scopes:                []string{"*"},
	})
	if err != nil {
		t.Fatal(err)
	}
	u, err := url.Parse(raw)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	want := map[string]string{
		"response_type":         "code",
		"client_id":             "persona",
		"redirect_uri":          "snya://oauth/callback",
		"scope":                 "*",
		"state":                 p.State,
		"code_challenge":        p.Challenge,
		"code_challenge_method": "S256",
		"prompt":                "login",
	}
	for k, v := range want {
		if got := q.Get(k); got != v {
			t.Errorf("%s = %q, want %q", k, got, v)
		}
	}
	if q.Has("client_secret") {
		t.Error("authorization URL carries a client secret")
	}
	if got := strings.Count(raw, "scope="); got != 1 {
		t.Errorf("scope appears %d times in %s", got, raw)
	}
}

func TestPKCEAuthorizationURLErrors(t *testing.T) {
	p, err := NewPKCE()
	if err != nil {
		t.Fatal(err)
	}
	base := Config{
		AuthorizationEndpoint: "https://api.example/oauth/authorize",
		ClientID:              "persona",
		RedirectURI:           "snya://oauth/callback",
	}
	for name, mutate := range map[string]func(*Config){
		"endpoint": func(c *Config) { c.AuthorizationEndpoint = "ftp://api.example/authorize" },
		"client":   func(c *Config) { c.ClientID = " " },
		"redirect": func(c *Config) { c.RedirectURI = "not a uri" },
		"fragment": func(c *Config) { c.RedirectURI = "snya://oauth/callback#x" },
	} {
		cfg := base
		mutate(&cfg)
		if _, err := p.AuthorizationURL(cfg); !errors.Is(err, ErrInvalidRequest) {
			t.Errorf("%s: got %v, want ErrInvalidRequest", name, err)
		}
	}
	if _, err := (PKCE{}).AuthorizationURL(base); !errors.Is(err, ErrInvalidRequest) {
		t.Errorf("zero PKCE: got %v, want ErrInvalidRequest", err)
	}
}

func TestAuthorizeCode(t *testing.T) {
	var authURL, callbackScheme string
	code, err := authorizeCode(context.Background(), Config{
		AuthorizationEndpoint: "https://api.example/oauth/authorize",
		ClientID:              "persona",
		RedirectURI:           "snya://oauth/callback",
		Scopes:                []string{"*"},
	}, func() (Authenticator, error) {
		return funcAuthenticator(func(ctx context.Context, raw, scheme string) (string, error) {
			authURL, callbackScheme = raw, scheme
			u, err := url.Parse(raw)
			if err != nil {
				return "", err
			}
			q := u.Query()
			return "snya://oauth/callback?code=the-code&state=" + url.QueryEscape(q.Get("state")), nil
		}), nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if callbackScheme != "snya" {
		t.Errorf("callbackScheme = %q, want snya", callbackScheme)
	}
	u, err := url.Parse(authURL)
	if err != nil {
		t.Fatal(err)
	}
	q := u.Query()
	if q.Get("code_challenge_method") != "S256" || q.Get("client_id") != "persona" || q.Get("state") == "" {
		t.Errorf("authURL = %s", authURL)
	}
	if q.Has("client_secret") {
		t.Errorf("authURL has client_secret: %s", authURL)
	}
	sum := sha256.Sum256([]byte(code.Verifier))
	if want := base64.RawURLEncoding.EncodeToString(sum[:]); q.Get("code_challenge") != want {
		t.Errorf("code_challenge = %q, want S256 of returned verifier %q", q.Get("code_challenge"), code.Verifier)
	}
	if code.Value != "the-code" || code.RedirectURI != "snya://oauth/callback" || code.Verifier == "" {
		t.Errorf("code = %+v", code)
	}
}

func TestAuthorizeCodeCancel(t *testing.T) {
	_, err := authorizeCode(context.Background(), Config{
		AuthorizationEndpoint: "https://api.example/oauth/authorize",
		ClientID:              "persona",
		RedirectURI:           "snya://oauth/callback",
	}, func() (Authenticator, error) {
		return funcAuthenticator(func(context.Context, string, string) (string, error) {
			return "", ErrCanceled
		}), nil
	})
	if !errors.Is(err, ErrCanceled) {
		t.Errorf("got %v, want ErrCanceled", err)
	}
}

func TestAuthorizeCodeHTTPRedirectRejected(t *testing.T) {
	called := false
	_, err := authorizeCode(context.Background(), Config{
		AuthorizationEndpoint: "https://api.example/oauth/authorize",
		ClientID:              "persona",
		RedirectURI:           "http://127.0.0.1:42872/oauth/callback",
	}, func() (Authenticator, error) {
		called = true
		return funcAuthenticator(func(context.Context, string, string) (string, error) {
			return "", nil
		}), nil
	})
	if !errors.Is(err, ErrInvalidRequest) {
		t.Errorf("got %v, want ErrInvalidRequest", err)
	}
	if called {
		t.Error("presented an HTTP redirect URI in the native session")
	}
}

func TestAuthorizeCodeCallbackChecks(t *testing.T) {
	cfg := Config{
		AuthorizationEndpoint: "https://api.example/oauth/authorize",
		ClientID:              "persona",
		RedirectURI:           "snya://oauth/callback",
	}
	cases := []struct {
		name     string
		callback func(state string) string
		want     error
	}{
		{"error", func(string) string { return "snya://oauth/callback?error=access_denied&error_description=no" }, nil},
		{"state", func(string) string { return "snya://oauth/callback?code=x&state=wrong" }, ErrInvalidRequest},
		{"missing code", func(state string) string { return "snya://oauth/callback?state=" + state }, ErrFailed},
		{"wrong redirect", func(state string) string { return "snya://elsewhere/callback?code=x&state=" + state }, ErrInvalidRequest},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := authorizeCode(context.Background(), cfg, func() (Authenticator, error) {
				return funcAuthenticator(func(ctx context.Context, raw, scheme string) (string, error) {
					u, err := url.Parse(raw)
					if err != nil {
						return "", err
					}
					return tc.callback(u.Query().Get("state")), nil
				}), nil
			})
			if tc.want == nil {
				if err == nil || err.Error() != "no" {
					t.Errorf("got %v, want provider error text \"no\"", err)
				}
			} else if !errors.Is(err, tc.want) {
				t.Errorf("got %v, want %v", err, tc.want)
			}
		})
	}
}

type funcAuthenticator func(context.Context, string, string) (string, error)

func (f funcAuthenticator) Authenticate(ctx context.Context, authURL, callbackScheme string) (string, error) {
	return f(ctx, authURL, callbackScheme)
}
