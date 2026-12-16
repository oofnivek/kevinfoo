package server

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"bookmarks/internal/science"
	"bookmarks/internal/web"
)

func requestScience(t *testing.T, method, path string) *httptest.ResponseRecorder {
	t.Helper()
	renderer, err := web.NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	mux.HandleFunc("GET /p3-science", scienceList(renderer, slog.Default()))
	mux.HandleFunc("GET /p3-science/{number}", sciencePaper(renderer, slog.Default()))
	mux.HandleFunc("POST /p3-science/{number}/answers", scienceAnswers(slog.Default()))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func TestScienceListLinksToEveryPaper(t *testing.T) {
	body := requestScience(t, "GET", "/p3-science").Body.String()
	for _, p := range science.Papers() {
		if !strings.Contains(body, fmt.Sprintf(`href="/p3-science/%d"`, p.Number)) || !strings.Contains(body, p.Title()) {
			t.Errorf("list does not link to %s", p.Title())
		}
	}
}

func TestSciencePapersDoNotContainAnswers(t *testing.T) {
	for _, p := range science.Papers() {
		body := requestScience(t, "GET", fmt.Sprintf("/p3-science/%d", p.Number)).Body.String()
		if !strings.Contains(body, p.Topics[0].Questions[0].Text) {
			t.Errorf("%s does not contain its questions", p.Title())
		}
		if strings.Contains(body, `"answer":`) || strings.Contains(body, `"why":`) {
			t.Errorf("%s contains answer fields", p.Title())
		}
		for i, a := range p.Answers() {
			if strings.Contains(body, a.Why) {
				t.Errorf("%s contains the explanation for question %d", p.Title(), i+1)
			}
		}
	}
}

func TestSciencePaperAnswers(t *testing.T) {
	want := map[int]string{
		1: "BDACBADCDABACDBADBCADCBDC",
		2: "CBADCBDACBDABADCBADCABDCA",
		3: "BDACABDCBDACADBCCBADBCDAB",
		4: "CADBCBADCABCDABDACBCDBADA",
	}
	for _, p := range science.Papers() {
		rec := requestScience(t, "POST", fmt.Sprintf("/p3-science/%d/answers", p.Number))
		var answers []science.Answer
		if err := json.Unmarshal(rec.Body.Bytes(), &answers); err != nil {
			t.Fatal(err)
		}
		var key strings.Builder
		for _, a := range answers {
			key.WriteString(a.Letter)
		}
		if key.String() != want[p.Number] {
			t.Errorf("%s answers = %s, want %s", p.Title(), key.String(), want[p.Number])
		}
	}
}

func TestUnknownSciencePaper(t *testing.T) {
	for _, path := range []string{"/p3-science/0", "/p3-science/999", "/p3-science/abc"} {
		if code := requestScience(t, "GET", path).Code; code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, code)
		}
		if code := requestScience(t, "POST", path+"/answers").Code; code != http.StatusNotFound {
			t.Errorf("POST %s/answers = %d, want 404", path, code)
		}
	}
}
