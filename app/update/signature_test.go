package update

import (
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestVerifyDetached(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("key: %v", err)
	}
	previous := PublicKeyBase64
	PublicKeyBase64 = base64.StdEncoding.EncodeToString(publicKey)
	defer func() { PublicKeyBase64 = previous }()

	data := []byte("abc123  todoflow.exe\n")
	signature := ed25519.Sign(privateKey, data)
	encoded := base64.StdEncoding.EncodeToString(signature)

	if !SignatureAvailable() {
		t.Fatal("signature should be available")
	}
	if err := VerifyDetached(string(data), encoded); err != nil {
		t.Fatalf("verify: %v", err)
	}
	if err := VerifyDetached("tampered", encoded); err == nil {
		t.Fatal("expected verification failure for tampered data")
	}
	if err := VerifyDetached(string(data), "not-base64"); err == nil {
		t.Fatal("expected failure for invalid signature encoding")
	}
}

func TestVerifyFile(t *testing.T) {
	publicKey, privateKey, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatalf("key: %v", err)
	}
	previous := PublicKeyBase64
	PublicKeyBase64 = base64.StdEncoding.EncodeToString(publicKey)
	defer func() { PublicKeyBase64 = previous }()

	dir := t.TempDir()
	dataPath := filepath.Join(dir, "SHA256SUMS.txt")
	sigPath := dataPath + ".sig"
	data := []byte("hash  file.zip\n")
	if err := os.WriteFile(dataPath, data, 0o600); err != nil {
		t.Fatal(err)
	}
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(privateKey, data))
	if err := os.WriteFile(sigPath, []byte(sig), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := VerifyFile(dataPath, sigPath); err != nil {
		t.Fatalf("verify file: %v", err)
	}
	if err := os.WriteFile(dataPath, []byte("tampered\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := VerifyFile(dataPath, sigPath); err == nil {
		t.Fatal("expected tamper detection")
	}
}

func TestSignatureUnavailable(t *testing.T) {
	previous := PublicKeyBase64
	PublicKeyBase64 = ""
	defer func() { PublicKeyBase64 = previous }()
	if SignatureAvailable() {
		t.Fatal("should be unavailable")
	}
	if err := VerifyDetached("x", "y"); err == nil {
		t.Fatal("expected error when no public key")
	}
}
