package science

import (
	"strings"
	"testing"
)

func TestPapersAreWellFormed(t *testing.T) {
	seen := map[string]string{}
	total := 0
	for _, level := range Levels() {
		total += len(level.Papers())
		for i, p := range level.Papers() {
			if p.Number != i+1 {
				t.Errorf("%s is at position %d", p.Title(), i+1)
			}
		}
	}
	if total != len(papers) {
		t.Errorf("Levels covers %d of %d papers", total, len(papers))
	}
	for _, p := range papers {
		if p.Count() != 25 {
			t.Errorf("%s has %d questions, want 25", p.Title(), p.Count())
		}
		for _, topic := range p.Topics {
			for _, q := range topic.Questions {
				if other, ok := seen[q.Text]; ok {
					t.Errorf("%q is in both %s and %s", q.Text, other, p.Title())
				}
				seen[q.Text] = p.Title()
				if len(q.Options) != 4 || len(q.answer) != 1 || !strings.Contains("ABCD", q.answer) || q.why == "" {
					t.Errorf("%q needs 4 options, an answer from A to D and an explanation", q.Text)
				}
				options := map[string]bool{}
				for _, o := range q.Options {
					if options[o] {
						t.Errorf("%q repeats the option %q", q.Text, o)
					}
					options[o] = true
				}
			}
		}
	}
}

func TestEveryLockedPaperHasItsOwnPassword(t *testing.T) {
	seen := map[string]bool{}
	for _, p := range papers {
		if p.Open() {
			if p.passwordHash != "" {
				t.Errorf("%s is open but has a password", p.Title())
			}
			continue
		}
		if len(p.passwordHash) != 64 || seen[p.passwordHash] {
			t.Errorf("%s needs its own hash from cmd/paperpassword", p.Title())
		}
		seen[p.passwordHash] = true
	}
}

func TestCheckPassword(t *testing.T) {
	p := Paper{Level: 3, Number: 1}
	if p.CheckPassword("") {
		t.Error("a paper without a hash can be opened")
	}
	hash, err := HashPassword(p.Path(), "ABC234")
	if err != nil {
		t.Fatal(err)
	}
	p.passwordHash = hash
	for password, want := range map[string]bool{"ABC234": true, " abc234 ": true, "ABC235": false, "": false} {
		if got := p.CheckPassword(password); got != want {
			t.Errorf("CheckPassword(%q) = %t, want %t", password, got, want)
		}
	}
}
