// Command paperpassword makes a password for a practice paper. Give the
// password to the parent and put the hash in internal/science/science.go.
//
//	go run ./cmd/paperpassword /p4-science/2
package main

import (
	"crypto/rand"
	"fmt"
	"log"
	"math/big"
	"os"
	"strings"

	"bookmarks/internal/science"
)

const (
	// No 0, O, 1, I or L, which are easy to mix up.
	letters = "ABCDEFGHJKMNPQRSTUVWXYZ"
	digits  = "23456789"
	length  = 6
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: paperpassword <paper path>...")
	}
	for _, path := range os.Args[1:] {
		password := newPassword()
		hash, err := science.HashPassword(path, password)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Println(path, password, hash)
	}
}

// newPassword returns a random password with at least one letter and one digit.
func newPassword() string {
	alphabet := letters + digits
	for {
		var b strings.Builder
		for range length {
			n, err := rand.Int(rand.Reader, big.NewInt(int64(len(alphabet))))
			if err != nil {
				log.Fatal(err)
			}
			b.WriteByte(alphabet[n.Int64()])
		}
		if p := b.String(); strings.ContainsAny(p, letters) && strings.ContainsAny(p, digits) {
			return p
		}
	}
}
