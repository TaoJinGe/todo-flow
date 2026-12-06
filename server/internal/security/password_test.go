package security

import (
	"strings"
	"testing"
)

func TestArgon2HashAndVerify(t *testing.T) {
	hasher := NewArgon2Hasher()
	encoded, err := hasher.Hash("correct horse battery staple")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if !strings.HasPrefix(encoded, "$argon2id$v=19$m=65536,t=3,p=4$") {
		t.Fatalf("unexpected hash format: %q", encoded)
	}
	if !hasher.Verify("correct horse battery staple", encoded) {
		t.Fatal("Verify() = false for the correct password")
	}
	if hasher.Verify("wrong password", encoded) {
		t.Fatal("Verify() = true for a wrong password")
	}
	if hasher.Verify("", encoded) {
		t.Fatal("Verify() = true for an empty password")
	}
}

func TestArgon2HashUsesRandomSalt(t *testing.T) {
	hasher := NewArgon2Hasher()
	first, err := hasher.Hash("same-password")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	second, err := hasher.Hash("same-password")
	if err != nil {
		t.Fatalf("Hash() error = %v", err)
	}
	if first == second {
		t.Fatal("two hashes of the same password must differ (random salt)")
	}
	if !hasher.Verify("same-password", first) || !hasher.Verify("same-password", second) {
		t.Fatal("both hashes must verify")
	}
}

func TestArgon2VerifyRejectsMalformedHashes(t *testing.T) {
	hasher := NewArgon2Hasher()
	malformed := []string{
		"",
		"plain-text",
		"$argon2i$v=19$m=65536,t=3,p=4$c29tZXNhbHQ$aGFzaA",
		"$argon2id$v=19$m=65536,t=3,p=4$not base64!$aGFzaA",
		"$argon2id$v=19$m=1,t=3,p=4$c29tZXNhbHQ$aGFzaA",
		"$argon2id$v=19$m=65536,t=99,p=4$c29tZXNhbHQ$aGFzaA",
		"$argon2id$v=19$m=65536,t=3$c29tZXNhbHQ$aGFzaA",
		"$argon2id$v=19$m=65536,t=3,p=4$c29tZXNhbHQ",
	}
	for _, encoded := range malformed {
		if hasher.Verify("password", encoded) {
			t.Fatalf("Verify() = true for malformed hash %q", encoded)
		}
	}
}
