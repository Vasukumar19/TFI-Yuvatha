package matchmaking

import (
	"crypto/rand"
	"strings"
)

// GenerateInviteCode creates an 8-character CSPRNG code from the 32-char unambiguous alphabet.
// Because len(InviteAlphabet) == 32 (power of 2), masking with 0x1f has zero modulo bias.
func GenerateInviteCode() (string, error) {
	return randomFromAlphabet(InviteCodeLen)
}

func GenerateTicketCode() (string, error) {
	suffix, err := randomFromAlphabet(6)
	if err != nil {
		return "", err
	}
	return "MM-" + suffix, nil
}

func NormalizeInviteCode(code string) (string, error) {
	c := strings.ToUpper(strings.TrimSpace(code))
	if len(c) != InviteCodeLen {
		return "", ErrInvalidCode
	}
	for i := 0; i < len(c); i++ {
		if !strings.ContainsRune(InviteAlphabet, rune(c[i])) {
			return "", ErrInvalidCode
		}
	}
	return c, nil
}

func randomFromAlphabet(n int) (string, error) {
	buf := make([]byte, n)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	out := make([]byte, n)
	for i := 0; i < n; i++ {
		out[i] = InviteAlphabet[buf[i]&31]
	}
	return string(out), nil
}