// Package auth verifies Firebase ID tokens and maps them to app users.
package auth

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/json"
	"encoding/pem"
	"errors"
	"fmt"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

// Claims is the part of a verified token the app cares about.
type Claims struct {
	UID   string
	Email string
	Name  string
}

// Verifier turns a bearer token into Claims.
type Verifier interface {
	Verify(ctx context.Context, idToken string) (Claims, error)
}

var ErrInvalidToken = errors.New("invalid token")

const certURL = "https://www.googleapis.com/robot/v1/metadata/x509/securetoken@system.gserviceaccount.com"

var maxAgeRe = regexp.MustCompile(`max-age=(\d+)`)

// FirebaseVerifier checks Firebase ID tokens against Google's public keys.
type FirebaseVerifier struct {
	projectID string
	client    *http.Client
	keysURL   string // certURL unless a test overrides it

	mu      sync.RWMutex
	keys    map[string]*rsa.PublicKey
	expires time.Time

	// refreshMu serialises key fetches; lastFetch limits how often an unknown
	// kid can make us call Google, so bad tokens cannot trigger a fetch per request.
	refreshMu sync.Mutex
	lastFetch time.Time
	now       func() time.Time
}

// minRefreshInterval is the shortest gap between two key fetches.
const minRefreshInterval = time.Minute

func NewFirebaseVerifier(projectID string) *FirebaseVerifier {
	return &FirebaseVerifier{
		projectID: projectID,
		client:    &http.Client{Timeout: 10 * time.Second},
		now:       time.Now,
	}
}

func (v *FirebaseVerifier) Verify(ctx context.Context, idToken string) (Claims, error) {
	claims := jwt.MapClaims{}
	keyFunc := func(t *jwt.Token) (any, error) {
		kid, _ := t.Header["kid"].(string)
		if kid == "" {
			return nil, errors.New("missing kid header")
		}
		key, err := v.key(ctx, kid)
		if err != nil {
			return nil, err
		}
		return key, nil
	}
	_, err := jwt.ParseWithClaims(idToken, claims, keyFunc,
		jwt.WithValidMethods([]string{"RS256"}),
		jwt.WithAudience(v.projectID),
		jwt.WithIssuer("https://securetoken.google.com/"+v.projectID),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil {
		return Claims{}, fmt.Errorf("%w: %v", ErrInvalidToken, err)
	}
	sub, _ := claims["sub"].(string)
	if sub == "" || len(sub) > 128 {
		return Claims{}, fmt.Errorf("%w: bad subject", ErrInvalidToken)
	}
	// Firebase requires auth_time to be present and in the past.
	authTime, _ := claims["auth_time"].(float64)
	if authTime <= 0 || time.Unix(int64(authTime), 0).After(v.now().Add(time.Minute)) {
		return Claims{}, fmt.Errorf("%w: bad auth_time", ErrInvalidToken)
	}
	email, _ := claims["email"].(string)
	name, _ := claims["name"].(string)
	return Claims{UID: sub, Email: email, Name: name}, nil
}

func (v *FirebaseVerifier) key(ctx context.Context, kid string) (*rsa.PublicKey, error) {
	v.mu.RLock()
	k, ok := v.keys[kid]
	fresh := v.now().Before(v.expires)
	v.mu.RUnlock()
	if ok && fresh {
		return k, nil
	}
	if fresh && !ok {
		// Keys are current but the kid is unknown: only refetch if we have not
		// fetched recently (Google rotates keys, but not every minute).
		v.refreshMu.Lock()
		recent := v.now().Sub(v.lastFetch) < minRefreshInterval
		v.refreshMu.Unlock()
		if recent {
			return nil, errors.New("unknown signing key")
		}
	}
	if err := v.refresh(ctx); err != nil {
		if ok {
			return k, nil // keep using the cached key if Google is briefly unreachable
		}
		return nil, err
	}
	v.mu.RLock()
	defer v.mu.RUnlock()
	k, ok = v.keys[kid]
	if !ok {
		return nil, errors.New("unknown signing key")
	}
	return k, nil
}

func (v *FirebaseVerifier) certURL() string {
	if v.keysURL != "" {
		return v.keysURL
	}
	return certURL
}

func (v *FirebaseVerifier) refresh(ctx context.Context) error {
	v.refreshMu.Lock()
	defer v.refreshMu.Unlock()
	// Another request may have refreshed while we waited for the lock.
	if v.now().Sub(v.lastFetch) < time.Second {
		return nil
	}
	v.lastFetch = v.now()

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, v.certURL(), nil)
	if err != nil {
		return err
	}
	resp, err := v.client.Do(req)
	if err != nil {
		return fmt.Errorf("fetch signing keys: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("fetch signing keys: status %d", resp.StatusCode)
	}
	var certs map[string]string
	if err := json.NewDecoder(resp.Body).Decode(&certs); err != nil {
		return fmt.Errorf("decode signing keys: %w", err)
	}
	keys := make(map[string]*rsa.PublicKey, len(certs))
	for kid, pemText := range certs {
		block, _ := pem.Decode([]byte(pemText))
		if block == nil {
			continue
		}
		cert, err := x509.ParseCertificate(block.Bytes)
		if err != nil {
			continue
		}
		if pub, ok := cert.PublicKey.(*rsa.PublicKey); ok {
			keys[kid] = pub
		}
	}
	if len(keys) == 0 {
		return errors.New("no usable signing keys")
	}
	ttl := time.Hour
	if m := maxAgeRe.FindStringSubmatch(resp.Header.Get("Cache-Control")); len(m) == 2 {
		if secs, err := strconv.Atoi(m[1]); err == nil && secs > 0 {
			ttl = time.Duration(secs) * time.Second
		}
	}
	v.mu.Lock()
	v.keys = keys
	v.expires = time.Now().Add(ttl)
	v.mu.Unlock()
	return nil
}

// DevVerifier accepts tokens shaped like "dev:<name>". Local testing only.
type DevVerifier struct{}

func (DevVerifier) Verify(_ context.Context, token string) (Claims, error) {
	name, ok := strings.CutPrefix(token, "dev:")
	if !ok || name == "" || len(name) > 64 {
		return Claims{}, ErrInvalidToken
	}
	return Claims{UID: "dev-" + name, Email: name + "@dev.local", Name: name}, nil
}
