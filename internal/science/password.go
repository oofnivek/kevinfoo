package science

import (
	"crypto/pbkdf2"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"strings"
)

// passwordRounds makes each guess slow, because the passwords are short and
// their hashes are in the source code.
const passwordRounds = 200_000

// HashPassword returns the hash to store for a paper's password. Letter case
// and surrounding spaces do not matter. The path is the salt, so a hash only
// works for its own paper.
func HashPassword(path, password string) (string, error) {
	password = strings.ToUpper(strings.TrimSpace(password))
	key, err := pbkdf2.Key(sha256.New, password, []byte("paper:"+path), passwordRounds, sha256.Size)
	if err != nil {
		return "", err
	}
	return hex.EncodeToString(key), nil
}

// CheckPassword reports whether password opens the paper. A paper without a
// stored hash cannot be opened.
func (p Paper) CheckPassword(password string) bool {
	if p.passwordHash == "" || len(password) > 64 {
		return false
	}
	hash, err := HashPassword(p.Path(), password)
	return err == nil && subtle.ConstantTimeCompare([]byte(hash), []byte(p.passwordHash)) == 1
}
