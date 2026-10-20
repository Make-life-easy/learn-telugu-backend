package auth

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/json"
	"encoding/pem"
	"errors"
	"math/big"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const testProject = "telugu-test"

type keyServer struct {
	key     *rsa.PrivateKey
	fetches atomic.Int32
	srv     *httptest.Server
}

func newKeyServer(t *testing.T) *keyServer {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Hour),
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	certPEM := string(pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}))
	ks := &keyServer{key: key}
	ks.srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		ks.fetches.Add(1)
		w.Header().Set("Cache-Control", "public, max-age=3600")
		_ = json.NewEncoder(w).Encode(map[string]string{"kid-1": certPEM})
	}))
	t.Cleanup(ks.srv.Close)
	return ks
}

func (ks *keyServer) verifier() *FirebaseVerifier {
	v := NewFirebaseVerifier(testProject)
	v.keysURL = ks.srv.URL
	return v
}

func (ks *keyServer) sign(t *testing.T, kid string, edit func(jwt.MapClaims)) string {
	t.Helper()
	now := time.Now()
	c := jwt.MapClaims{
		"iss":       "https://securetoken.google.com/" + testProject,
		"aud":       testProject,
		"sub":       "uid-123",
		"email":     "asha@example.com",
		"name":      "Asha",
		"iat":       now.Add(-time.Minute).Unix(),
		"exp":       now.Add(time.Hour).Unix(),
		"auth_time": now.Add(-time.Minute).Unix(),
	}
	if edit != nil {
		edit(c)
	}
	tok := jwt.NewWithClaims(jwt.SigningMethodRS256, c)
	tok.Header["kid"] = kid
	s, err := tok.SignedString(ks.key)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

func TestFirebaseVerifier(t *testing.T) {
	ks := newKeyServer(t)
	tests := []struct {
		name string
		kid  string
		edit func(jwt.MapClaims)
		ok   bool
	}{
		{name: "valid", kid: "kid-1", ok: true},
		{name: "wrong audience", kid: "kid-1", edit: func(c jwt.MapClaims) { c["aud"] = "other" }},
		{name: "wrong issuer", kid: "kid-1", edit: func(c jwt.MapClaims) { c["iss"] = "https://evil.example" }},
		{name: "expired", kid: "kid-1", edit: func(c jwt.MapClaims) { c["exp"] = time.Now().Add(-time.Minute).Unix() }},
		{name: "missing auth_time", kid: "kid-1", edit: func(c jwt.MapClaims) { delete(c, "auth_time") }},
		{name: "auth_time in future", kid: "kid-1", edit: func(c jwt.MapClaims) { c["auth_time"] = time.Now().Add(time.Hour).Unix() }},
		{name: "empty subject", kid: "kid-1", edit: func(c jwt.MapClaims) { c["sub"] = "" }},
		{name: "unknown kid", kid: "kid-9"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c, err := ks.verifier().Verify(context.Background(), ks.sign(t, tt.kid, tt.edit))
			if tt.ok {
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if c.UID != "uid-123" || c.Email != "asha@example.com" || c.Name != "Asha" {
					t.Fatalf("unexpected claims: %+v", c)
				}
				return
			}
			if !errors.Is(err, ErrInvalidToken) {
				t.Fatalf("expected ErrInvalidToken, got %v", err)
			}
		})
	}
}

func TestFirebaseVerifierLimitsKeyFetches(t *testing.T) {
	ks := newKeyServer(t)
	v := ks.verifier()
	if _, err := v.Verify(context.Background(), ks.sign(t, "kid-1", nil)); err != nil {
		t.Fatalf("valid token: %v", err)
	}
	// A flood of tokens with an unknown kid must not cause a fetch per request.
	for range 50 {
		_, _ = v.Verify(context.Background(), ks.sign(t, "kid-unknown", nil))
	}
	if got := ks.fetches.Load(); got != 1 {
		t.Fatalf("expected 1 key fetch, got %d", got)
	}
}
