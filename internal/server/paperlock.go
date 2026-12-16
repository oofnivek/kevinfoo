package server

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"strconv"
	"strings"
	"time"

	"bookmarks/internal/auth"
	"bookmarks/internal/science"
)

const (
	paperCookie = "paper"
	// unlockTTL is long enough to do a paper offline and check it later.
	unlockTTL = 24 * time.Hour
)

// paperLock remembers, in a signed cookie, which papers a browser has opened
// with the right password.
type paperLock struct {
	secret string
}

// unlock lets this browser open the paper until unlockTTL has passed.
func (l paperLock) unlock(w http.ResponseWriter, r *http.Request, paper science.Paper) {
	expires := time.Now().Add(unlockTTL)
	expiry := strconv.FormatInt(expires.Unix(), 10)
	http.SetCookie(w, &http.Cookie{
		Name:     paperCookie,
		Value:    expiry + "." + l.sign(paper, expiry),
		Path:     paper.Path(),
		HttpOnly: true,
		Secure:   auth.IsHTTPS(r),
		SameSite: http.SameSiteLaxMode,
		Expires:  expires,
	})
}

// unlocked reports whether this browser may open the paper.
func (l paperLock) unlocked(r *http.Request, paper science.Paper) bool {
	if paper.Open() {
		return true
	}
	c, err := r.Cookie(paperCookie)
	if err != nil {
		return false
	}
	expiry, signature, _ := strings.Cut(c.Value, ".")
	if !hmac.Equal([]byte(signature), []byte(l.sign(paper, expiry))) {
		return false
	}
	seconds, err := strconv.ParseInt(expiry, 10, 64)
	return err == nil && time.Now().Unix() < seconds
}

func (l paperLock) sign(paper science.Paper, expiry string) string {
	mac := hmac.New(sha256.New, []byte(l.secret))
	mac.Write([]byte("paper|" + paper.Path() + "|" + expiry))
	return hex.EncodeToString(mac.Sum(nil))
}
