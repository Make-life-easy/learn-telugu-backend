package auth

import (
	"context"
	"errors"
	"testing"
)

func TestDevVerifierAcceptsDevTokens(t *testing.T) {
	c, err := DevVerifier{}.Verify(context.Background(), "dev:asha")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if c.UID != "dev-asha" || c.Email != "asha@dev.local" {
		t.Fatalf("unexpected claims: %+v", c)
	}
}

func TestDevVerifierRejectsOtherTokens(t *testing.T) {
	for _, tok := range []string{"", "dev:", "abc", "Bearer dev:x"} {
		if _, err := (DevVerifier{}).Verify(context.Background(), tok); !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("token %q: expected ErrInvalidToken, got %v", tok, err)
		}
	}
}
