package server

import (
	"encoding/json"
	"html"
	"log/slog"
	"net/http/httptest"
	"strings"
	"testing"

	"bookmarks/internal/science"
	"bookmarks/internal/web"
)

func TestSciencePageDoesNotContainAnswers(t *testing.T) {
	renderer, err := web.NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	sciencePage(renderer, slog.Default())(rec, httptest.NewRequest("GET", "/p3-science", nil))

	body := html.UnescapeString(rec.Body.String())
	if !strings.Contains(body, "Which one of these is a living thing?") {
		t.Fatal("page does not contain the questions")
	}
	if strings.Contains(body, `"answer":`) || strings.Contains(body, `"why":`) {
		t.Error("page contains answer fields")
	}
	for i, a := range science.Answers() {
		if strings.Contains(body, a.Why) {
			t.Errorf("page contains the explanation for question %d", i+1)
		}
	}
}

func TestScienceAnswers(t *testing.T) {
	rec := httptest.NewRecorder()
	scienceAnswers(slog.Default())(rec, httptest.NewRequest("POST", "/p3-science/answers", nil))

	var answers []science.Answer
	if err := json.Unmarshal(rec.Body.Bytes(), &answers); err != nil {
		t.Fatal(err)
	}
	var key strings.Builder
	for _, a := range answers {
		key.WriteString(a.Letter)
		if a.Why == "" {
			t.Error("answer has no explanation")
		}
	}
	if want := "BDACBADCDABACDBADBCADCBDC"; key.String() != want {
		t.Errorf("answers = %s, want %s", key.String(), want)
	}
}
