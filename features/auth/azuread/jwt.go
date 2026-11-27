// ------------------------------------------------------------------------------------------------
// Discovering & caching, per issuer (1 issuer = 1 tenant), a keyfunc.Keyfunc - a jwt.Keyfunc
// (github.com/golang-jwt/jwt/v5) backed by that issuer's JSON Web Key Set, fetched & refreshed
// automatically by github.com/MicahParks/keyfunc. We only ever want 1 per issuer, since each one
// launches its own background refresh goroutine - hence the cache, kept for the process's life.
// ------------------------------------------------------------------------------------------------
package azuread

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"sync"

	"github.com/MicahParks/keyfunc/v3"
)

type keyfuncCache struct {
	mx       sync.Mutex
	byIssuer map[string]keyfunc.Keyfunc
	client   *http.Client
}

func newKeyfuncCache(client *http.Client) *keyfuncCache {
	return &keyfuncCache{byIssuer: map[string]keyfunc.Keyfunc{}, client: client}
}

func (c *keyfuncCache) get(ctx context.Context, issuer string) (keyfunc.Keyfunc, error) {
	// held during the whole creation, so that concurrent first requests can't each start a refresh goroutine
	c.mx.Lock()
	defer c.mx.Unlock()

	if kf, found := c.byIssuer[issuer]; found {
		return kf, nil
	}

	jwksURI, err := c.discoverJWKSURI(ctx, issuer)
	if err != nil {
		return nil, err
	}

	// the keyfunc's refresh goroutine lives as long as its context, so it must not be tied to the
	// context of the request that happens to trigger the creation - otherwise the keys would never
	// get refreshed after that request ends, and a signing key rotation would break all logins
	kf, err := keyfunc.NewDefaultCtx(context.Background(), []string{jwksURI})
	if err != nil {
		return nil, fmt.Errorf("could not build a key function from '%s': %w", jwksURI, err)
	}

	c.byIssuer[issuer] = kf

	return kf, nil
}

type oidcDiscoveryDoc struct {
	Issuer  string `json:"issuer"`
	JWKSURI string `json:"jwks_uri"`
}

// requireSecureURL only accepts https URLs, except for loopback hosts, for local setups & tests.
func requireSecureURL(rawURL string) error {
	u, err := url.Parse(rawURL)
	if err != nil {
		return fmt.Errorf("invalid URL '%s': %w", rawURL, err)
	}

	if u.Scheme == "https" {
		return nil
	}

	if u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1") {
		return nil
	}

	return fmt.Errorf("'%s' must use https", rawURL)
}

// discoverJWKSURI reads an issuer's standard OIDC discovery document to find its JWKS endpoint.
func (c *keyfuncCache) discoverJWKSURI(ctx context.Context, issuer string) (string, error) {
	if err := requireSecureURL(issuer); err != nil {
		return "", fmt.Errorf("unsafe issuer: %w", err)
	}

	discoveryURL := strings.TrimSuffix(issuer, "/") + "/.well-known/openid-configuration"

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, discoveryURL, nil)
	if err != nil {
		return "", err
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return "", fmt.Errorf("could not fetch OIDC discovery document: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("'%s' returned status %d", discoveryURL, resp.StatusCode)
	}

	var doc oidcDiscoveryDoc
	if err := json.NewDecoder(resp.Body).Decode(&doc); err != nil {
		return "", fmt.Errorf("could not parse OIDC discovery document: %w", err)
	}

	// the document must describe the issuer we're expecting tokens from
	if strings.TrimSuffix(doc.Issuer, "/") != strings.TrimSuffix(issuer, "/") {
		return "", fmt.Errorf("OIDC discovery document at '%s' declares issuer '%s', not '%s'", discoveryURL, doc.Issuer, issuer)
	}

	if doc.JWKSURI == "" {
		return "", fmt.Errorf("OIDC discovery document at '%s' has no 'jwks_uri'", discoveryURL)
	}

	if err := requireSecureURL(doc.JWKSURI); err != nil {
		return "", fmt.Errorf("unsafe 'jwks_uri': %w", err)
	}

	return doc.JWKSURI, nil
}
