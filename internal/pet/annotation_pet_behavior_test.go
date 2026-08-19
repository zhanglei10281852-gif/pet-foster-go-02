package pet

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestLoginSessionTTLStartsAtLogin(t *testing.T) {
	service, closeStore := testService(t)
	defer closeStore()
	ctx := context.Background()
	oldUpdate := time.Date(2026, 8, 18, 8, 0, 0, 0, time.UTC)
	if _, err := service.store.db.ExecContext(ctx, `UPDATE pet_users SET create_time=?,update_time=? WHERE username='testuser'`, formatStoredTime(oldUpdate), formatStoredTime(oldUpdate)); err != nil {
		t.Fatal(err)
	}
	token, _, expiresAt, err := service.Login(ctx, "testuser", "user123")
	if err != nil {
		t.Fatal(err)
	}
	expected := service.now().UTC().Add(24 * time.Hour)
	if !expiresAt.Equal(expected) {
		t.Fatalf("expiresAt = %s, want %s", expiresAt, expected)
	}
	if _, err := service.Authenticate(ctx, token); errors.Is(err, ErrUnauthenticated) {
		t.Fatalf("new session was already expired: %v", err)
	} else if err != nil {
		t.Fatal(err)
	}
}
