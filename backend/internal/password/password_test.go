package password_test

import (
	"errors"
	"strings"
	"testing"

	"golang.org/x/crypto/bcrypt"

	"github.com/iliaatmazhitov/nexus/internal/password"
)

func TestNewHasher(t *testing.T) {
	tests := []struct {
		name      string
		cost      int
		wantError bool
	}{
		{
			name:      "min cost",
			cost:      bcrypt.MinCost,
			wantError: false,
		},
		{
			name:      "max cost",
			cost:      bcrypt.MaxCost,
			wantError: false,
		},
		{
			name:      "less than min cost",
			cost:      bcrypt.MinCost - 1,
			wantError: true,
		},
		{
			name:      "more than max cost",
			cost:      bcrypt.MaxCost + 1,
			wantError: true,
		},
		{
			name:      "zero",
			cost:      0,
			wantError: true,
		},
		{
			name:      "negative",
			cost:      -1,
			wantError: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			h, err := password.NewHasher(tc.cost)
			if tc.wantError {
				if err == nil {
					t.Fatal("want error, got nil")
				}
				if !errors.Is(err, password.ErrInvalidCost) {
					t.Fatalf("want ErrInvalidCost, got %v", err)
				}
				if h != nil {
					t.Fatal("want nil hasher on error")
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if h == nil {
				t.Fatal("want non-nil hasher")
			}
		})
	}
}

func TestHasherHashAndVerify(t *testing.T) {
	hasher, err := password.NewHasher(bcrypt.MinCost)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hashed, err := hasher.Hash("test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if hashed == "" {
		t.Fatal("hash is empty")
	}
	if hashed == "test" {
		t.Fatal("hash equals plaintext")
	}

	ok, err := hasher.Verify("test", hashed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !ok {
		t.Fatal("verify returned false for correct password")
	}
}

func TestHasherVerifyWrongPassword(t *testing.T) {
	hasher, err := password.NewHasher(bcrypt.MinCost)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hashed, err := hasher.Hash("test")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	ok, err := hasher.Verify("test1", hashed)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if ok {
		t.Fatal("verify returned true for wrong password")
	}
}

func TestHasherHashDifferentHashesForSamePassword(t *testing.T) {
	hasher, err := password.NewHasher(bcrypt.MinCost)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	hash1, err := hasher.Hash("test")
	if err != nil {
		t.Fatalf("Hash #1: %v", err)
	}

	hash2, err := hasher.Hash("test")
	if err != nil {
		t.Fatalf("Hash #2: %v", err)
	}

	if hash1 == hash2 {
		t.Fatal("two hashes of the same password are equal - salt is not working")
	}
}

func TestHasherVerifyInvalidHash(t *testing.T) {
	hasher, err := password.NewHasher(bcrypt.MinCost)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tests := []struct {
		name string
		hash string
	}{
		{
			name: "not a hash",
			hash: "not-a-hash",
		},
		{
			name: "empty hash",
			hash: "",
		},
		{
			name: "looks like bcrypt but invalid",
			hash: "$2a$10$invalid",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			ok, err := hasher.Verify("any", tc.hash)
			if ok {
				t.Fatal("verify returned true for invalid hash")
			}
			if err == nil {
				t.Fatal("verify returned nil error for invalid hash")
			}
			if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
				t.Fatal("invalid hash was treated as wrong password")
			}
		})
	}
}

func TestHasherHashTooLongPassword(t *testing.T) {
	hasher, err := password.NewHasher(bcrypt.MinCost)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	longPassword := strings.Repeat("a", password.MaxPasswordLength+1)

	_, err = hasher.Hash(longPassword)
	if err == nil {
		t.Fatal("hash returned nil error for password longer than MaxPasswordLength")
	}
	if !errors.Is(err, password.ErrPasswordTooLong) {
		t.Fatalf("want ErrPasswordTooLong, got %v", err)
	}

	if errors.Is(err, bcrypt.ErrPasswordTooLong) {
		t.Fatal("bcrypt.ErrPasswordTooLong leaked - should be replaced, not wrapped")
	}
}

func TestHasherHashUnicode(t *testing.T) {
	hasher, err := password.NewHasher(bcrypt.MinCost)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	tests := []struct {
		name     string
		password string
		wantErr  bool
	}{
		{
			name:     "36 cyrillic letters = 72 bytes - valid",
			password: strings.Repeat("я", 36),
			wantErr:  false,
		},
		{
			name:     "37 cyrillic letters = 74 bytes - too long",
			password: strings.Repeat("я", 37),
			wantErr:  true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := len(tc.password); got != 72 && got != 74 {
				t.Fatalf("test setup: expected 72 or 74 bytes, got %d", got)
			}

			_, err := hasher.Hash(tc.password)
			if tc.wantErr {
				if err == nil {
					t.Fatal("want error for too long unicode password, got nil")
				}
				if !errors.Is(err, password.ErrPasswordTooLong) {
					t.Fatalf("want ErrPasswordTooLong, got %v", err)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error for valid unicode password: %v", err)
			}
		})
	}
}

func TestHasherVerifyTooLongPassword(t *testing.T) {
	hasher, err := password.NewHasher(bcrypt.MinCost)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	maxPassword := strings.Repeat("a", password.MaxPasswordLength)
	hash, err := hasher.Hash(maxPassword)
	if err != nil {
		t.Fatalf("hash: %v", err)
	}

	ok, err := hasher.Verify(maxPassword, hash)
	if err != nil {
		t.Fatalf("Verify original: %v", err)
	}
	if !ok {
		t.Fatal("Verify returned false for original password")
	}

	longerPassword := maxPassword + "x"
	ok, err = hasher.Verify(longerPassword, hash)
	if ok {
		t.Fatal("Verify returned true for password longer than MaxPasswordLength - bcrypt truncation bug")
	}
	if err == nil {
		t.Fatal("Verify returned nil error for password longer than MaxPasswordLength")
	}
	if !errors.Is(err, password.ErrPasswordTooLong) {
		t.Fatalf("want ErrPasswordTooLong, got %v", err)
	}
}

func TestHasherHashUsesConfiguredCost(t *testing.T) {
	const wantCost = bcrypt.MinCost
	hasher, err := password.NewHasher(wantCost)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hash, err := hasher.Hash("test")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}

	gotCost, err := bcrypt.Cost([]byte(hash))
	if err != nil {
		t.Fatalf("bcrypt.Cost: %v", err)
	}
	if gotCost != wantCost {
		t.Fatalf("want cost %d, got %d", wantCost, gotCost)
	}
}

func TestHasherHashPreservesWhitespace(t *testing.T) {
	hasher, err := password.NewHasher(bcrypt.MinCost)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hash, err := hasher.Hash(" test ")
	if err != nil {
		t.Fatalf("Hash: %v", err)
	}

	ok, err := hasher.Verify("test", hash)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if ok {
		t.Fatal("hash of \" test \" verified with \"test\" - whitespace not preserved")
	}

	ok, err = hasher.Verify(" test ", hash)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if !ok {
		t.Fatal("hash of \" test \" didn't verify with \" test \"")
	}
}

func TestHasherHashEmptyPassword(t *testing.T) {
	hasher, err := password.NewHasher(bcrypt.MinCost)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hash, err := hasher.Hash("")
	if err != nil {
		t.Fatalf("hash empty password: %v", err)
	}
	if hash == "" {
		t.Fatal("hash returned empty hash for empty password")
	}

	ok, err := hasher.Verify("", hash)
	if err != nil {
		t.Fatalf("verify empty password: %v", err)
	}
	if !ok {
		t.Fatal("verify returned false for empty password")
	}

	ok, err = hasher.Verify("non-empty", hash)
	if err != nil {
		t.Fatalf("verify non-empty against empty hash: %v", err)
	}
	if ok {
		t.Fatal("verify returned true for non-empty password against empty hash")
	}
}
