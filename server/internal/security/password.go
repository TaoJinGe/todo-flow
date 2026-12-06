// Package security implements password hashing, JWT handling and rate
// limiting. It has no HTTP or storage dependency.
package security

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"

	"golang.org/x/crypto/argon2"
)

// Argon2id parameters. They follow OWASP's minimum recommendation for
// password storage: 64 MiB memory, 3 iterations, 4 lanes, 32-byte key,
// 16-byte random salt. The encoded format is the standard PHC string:
//
//	$argon2id$v=19$m=65536,t=3,p=4$<salt>$<hash>
const (
	argonMemory      uint32 = 64 * 1024
	argonIterations  uint32 = 3
	argonParallelism uint8  = 4
	argonSaltLength         = 16
	argonKeyLength   uint32 = 32
)

// ErrInvalidHash is returned when an encoded password hash cannot be parsed.
var ErrInvalidHash = errors.New("invalid password hash")

// Hasher hashes and verifies passwords. Tests can substitute a fast fake.
type Hasher interface {
	Hash(password string) (string, error)
	Verify(password, encoded string) bool
}

// Argon2Hasher implements Hasher with Argon2id.
type Argon2Hasher struct{}

// NewArgon2Hasher returns the production password hasher.
func NewArgon2Hasher() *Argon2Hasher { return &Argon2Hasher{} }

// Hash derives an Argon2id hash with a fresh random salt.
func (*Argon2Hasher) Hash(password string) (string, error) {
	salt := make([]byte, argonSaltLength)
	if _, err := rand.Read(salt); err != nil {
		return "", fmt.Errorf("generate salt: %w", err)
	}
	key := argon2.IDKey([]byte(password), salt, argonIterations, argonMemory, argonParallelism, argonKeyLength)
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, argonMemory, argonIterations, argonParallelism,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key),
	), nil
}

// Verify checks password against an encoded Argon2id hash in constant time.
func (*Argon2Hasher) Verify(password, encoded string) bool {
	params, salt, want, err := decodeHash(encoded)
	if err != nil {
		return false
	}
	got := argon2.IDKey([]byte(password), salt, params.iterations, params.memory, params.parallelism, uint32(len(want)))
	return subtle.ConstantTimeCompare(got, want) == 1
}

type argonParams struct {
	memory      uint32
	iterations  uint32
	parallelism uint8
}

func decodeHash(encoded string) (argonParams, []byte, []byte, error) {
	parts := strings.Split(encoded, "$")
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return argonParams{}, nil, nil, ErrInvalidHash
	}
	if parts[2] != fmt.Sprintf("v=%d", argon2.Version) {
		return argonParams{}, nil, nil, ErrInvalidHash
	}
	params, err := parseArgonParams(parts[3])
	if err != nil {
		return argonParams{}, nil, nil, err
	}
	salt, err := base64.RawStdEncoding.DecodeString(parts[4])
	if err != nil || len(salt) == 0 {
		return argonParams{}, nil, nil, ErrInvalidHash
	}
	key, err := base64.RawStdEncoding.DecodeString(parts[5])
	if err != nil || len(key) == 0 {
		return argonParams{}, nil, nil, ErrInvalidHash
	}
	return params, salt, key, nil
}

func parseArgonParams(encoded string) (argonParams, error) {
	var params argonParams
	var memory, iterations, parallelism uint64
	for _, field := range strings.Split(encoded, ",") {
		key, value, ok := strings.Cut(field, "=")
		if !ok {
			return params, ErrInvalidHash
		}
		parsed, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return params, ErrInvalidHash
		}
		switch key {
		case "m":
			memory = parsed
		case "t":
			iterations = parsed
		case "p":
			parallelism = parsed
		default:
			return params, ErrInvalidHash
		}
	}
	// Bound the work factor so a corrupt database row cannot exhaust memory.
	if memory < 1024 || memory > 256*1024 || iterations < 1 || iterations > 10 || parallelism < 1 || parallelism > 16 {
		return params, ErrInvalidHash
	}
	params = argonParams{memory: uint32(memory), iterations: uint32(iterations), parallelism: uint8(parallelism)}
	return params, nil
}
