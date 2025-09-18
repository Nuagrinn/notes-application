package password

import (
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"fmt"
	"strings"

	"golang.org/x/crypto/argon2"
)

type Params struct {
	Memory  uint32
	Time    uint32
	Threads uint8
	SaltLen int
	KeyLen  uint32
}

var Default = Params{
	Memory:  64 * 1024,
	Time:    2,
	Threads: 4,
	SaltLen: 16,
	KeyLen:  32,
}

// Hash возвращает строку вида:
// argon2id$v=19$m=65536,t=2,p=4$<salt_b64>$<hash_b64>
func Hash(plain string, p Params) (string, error) {
	const errCtx = "password.Hash"
	fmt.Printf("DEBUG %s: hashing password (length=%d) with params m=%d,t=%d,p=%d\n", errCtx, len(plain), p.Memory, p.Time, p.Threads)

	salt := make([]byte, p.SaltLen)
	if _, err := rand.Read(salt); err != nil {
		fmt.Printf("DEBUG %s: failed to generate salt: %v\n", errCtx, err)
		return "", err
	}
	key := argon2.IDKey([]byte(plain), salt, p.Time, p.Memory, p.Threads, p.KeyLen)
	hash := fmt.Sprintf("argon2id$v=19$m=%d,t=%d,p=%d$%s$%s",
		p.Memory, p.Time, p.Threads,
		base64.RawStdEncoding.EncodeToString(salt),
		base64.RawStdEncoding.EncodeToString(key))

	fmt.Printf("DEBUG %s: generated hash (length=%d)\n", errCtx, len(hash))
	return hash, nil
}

func Verify(plain, encoded string) (bool, error) {
	const errCtx = "password.Verify"
	fmt.Printf("DEBUG %s: verifying password (length=%d) against hash (length=%d)\n", errCtx, len(plain), len(encoded))
	fmt.Printf("DEBUG %s: hash string: %q\n", errCtx, encoded)

	// Разбираем hash строку вручную через strings.Split для надежности
	parts := strings.Split(encoded, "$")
	if len(parts) != 5 {
		fmt.Printf("DEBUG %s: invalid hash format - expected 5 parts, got %d: %v\n", errCtx, len(parts), parts)
		return false, fmt.Errorf("invalid hash format")
	}

	if parts[0] != "argon2id" {
		fmt.Printf("DEBUG %s: invalid algorithm: %s\n", errCtx, parts[0])
		return false, fmt.Errorf("invalid algorithm")
	}

	// Парсим версию
	var ver int
	if _, err := fmt.Sscanf(parts[1], "v=%d", &ver); err != nil {
		fmt.Printf("DEBUG %s: failed to parse version: %v\n", errCtx, err)
		return false, err
	}

	// Парсим параметры
	var mem, time uint32
	var threads uint8
	if _, err := fmt.Sscanf(parts[2], "m=%d,t=%d,p=%d", &mem, &time, &threads); err != nil {
		fmt.Printf("DEBUG %s: failed to parse params: %v\n", errCtx, err)
		return false, err
	}

	saltB64 := parts[3]
	hashB64 := parts[4]

	fmt.Printf("DEBUG %s: parsed hash params - ver=%d mem=%d time=%d threads=%d\n", errCtx, ver, mem, time, threads)
	fmt.Printf("DEBUG %s: salt=%q hash=%q\n", errCtx, saltB64, hashB64)

	salt, err := base64.RawStdEncoding.DecodeString(saltB64)
	if err != nil {
		fmt.Printf("DEBUG %s: failed to decode salt: %v\n", errCtx, err)
		return false, err
	}
	want, err := base64.RawStdEncoding.DecodeString(hashB64)
	if err != nil {
		fmt.Printf("DEBUG %s: failed to decode hash: %v\n", errCtx, err)
		return false, err
	}

	got := argon2.IDKey([]byte(plain), salt, time, mem, threads, uint32(len(want)))
	result := subtle.ConstantTimeCompare(got, want) == 1

	fmt.Printf("DEBUG %s: password verification result: %v\n", errCtx, result)
	return result, nil
}
