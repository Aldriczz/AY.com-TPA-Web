package utils

import (
	"bytes"
	"testing"
	"time"

	"gitHub.com/Aldriczz/AY.com-backend/common/models"
)

func TestJWTRoundTripAndRejection(t *testing.T) {
	j := NewJWTUtil("access", "refresh", "ay", time.Minute, time.Hour)
	access, refresh, err := j.GenerateTokens(models.User{ID: "u1", IsAdmin: true})
	if err != nil {
		t.Fatal(err)
	}
	claims, err := j.ValidateAccessToken(access)
	if err != nil || claims.UserID != "u1" || !claims.IsAdmin {
		t.Fatalf("claims %+v, err %v", claims, err)
	}
	if _, err := j.ValidateAccessToken(refresh); err == nil {
		t.Error("refresh token accepted as access token")
	}
	if _, err := j.ValidateAccessToken(access + "x"); err == nil {
		t.Error("tampered token accepted")
	}
	expired, _, _ := NewJWTUtil("access", "refresh", "ay", -time.Minute, time.Hour).GenerateTokens(models.User{ID: "u1"})
	if _, err := j.ValidateAccessToken(expired); err == nil {
		t.Error("expired token accepted")
	}
}

func TestEncryptDecrypt(t *testing.T) {
	plain, key := []byte("identity card"), []byte("key")
	nonce, sealed, err := Encrypt(plain, key)
	if err != nil {
		t.Fatal(err)
	}
	if got, err := Decrypt(sealed, nonce, key); err != nil || !bytes.Equal(got, plain) {
		t.Fatalf("got %q, err %v", got, err)
	}
	if _, err := Decrypt(sealed, nonce, []byte("other")); err == nil {
		t.Error("wrong key accepted")
	}
	sealed[0] ^= 1
	if _, err := Decrypt(sealed, nonce, key); err == nil {
		t.Error("tampered ciphertext accepted")
	}
}

func TestDamerauLevenshtein(t *testing.T) {
	for _, tt := range []struct {
		a, b string
		want int
	}{
		{"", "abc", 3}, {"same", "SAME", 0}, {"kitten", "sitting", 3}, {"form", "from", 1},
	} {
		if got := DamerauLevenshtein(tt.a, tt.b); got != tt.want {
			t.Errorf("%q/%q: got %d, want %d", tt.a, tt.b, got, tt.want)
		}
	}
}

func TestValidatePassword(t *testing.T) {
	for password, want := range map[string]bool{
		"": false, "Ab1!": false, "lowercase1!": false, "UPPERCASE1!": false,
		"NoDigits!!": false, "NoSpecial1": false, "Str0ng!pass": true,
	} {
		if got, _ := ValidatePassword(password); got != want {
			t.Errorf("%q: got %v, want %v", password, got, want)
		}
	}
}

func TestValidateAge(t *testing.T) {
	now := time.Now()
	if ok, _ := ValidateAge(now.AddDate(-13, 0, -1)); !ok {
		t.Error("13-year-old rejected")
	}
	if ok, _ := ValidateAge(now.AddDate(-12, 0, 0)); ok {
		t.Error("12-year-old accepted")
	}
}
