package science

import (
	"strings"
	"testing"
)

func TestPapersAreWellFormed(t *testing.T) {
	seen := map[string]string{}
	for i, p := range Papers() {
		if p.Number != i+1 {
			t.Errorf("paper at position %d has number %d", i+1, p.Number)
		}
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
