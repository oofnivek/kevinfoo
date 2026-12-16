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
	handleScience(mux, renderer, slog.Default())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(method, path, nil))
	return rec
}

func allPapers() []science.Paper {
	var papers []science.Paper
	for _, level := range science.Levels() {
		papers = append(papers, level.Papers()...)
	}
	return papers
}

func TestScienceListsLinkToTheirOwnPapers(t *testing.T) {
	for _, level := range science.Levels() {
		body := requestScience(t, "GET", level.Path()).Body.String()
		for _, p := range allPapers() {
			linked := strings.Contains(body, fmt.Sprintf(`href="%s"`, p.Path())) && strings.Contains(body, p.Title())
			if want := p.Level == level; linked != want {
				t.Errorf("%s links to %s = %t, want %t", level.Path(), p.Title(), linked, want)
			}
		}
	}
}

func TestSciencePapersDoNotContainAnswers(t *testing.T) {
	for _, p := range allPapers() {
		body := requestScience(t, "GET", p.Path()).Body.String()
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
	want := map[string]string{
		"/p3-science/1": "BDACBADCDABACDBADBCADCBDC",
		"/p3-science/2": "CBADCBDACBDABADCBADCABDCA",
		"/p3-science/3": "BDACABDCBDACADBCCBADBCDAB",
		"/p3-science/4": "CADBCBADCABCDABDACBCDBADA",
		"/p4-science/1": "CADBBDACBDCABDCADBCABDCAC",
	}
	for _, p := range allPapers() {
		rec := requestScience(t, "POST", p.Path()+"/answers")
		var answers []science.Answer
		if err := json.Unmarshal(rec.Body.Bytes(), &answers); err != nil {
			t.Fatal(err)
		}
		var key strings.Builder
		for _, a := range answers {
			key.WriteString(a.Letter)
		}
		if key.String() != want[p.Path()] {
			t.Errorf("%s answers = %s, want %s", p.Title(), key.String(), want[p.Path()])
		}
	}
}

func TestUnknownSciencePaper(t *testing.T) {
	for _, path := range []string{"/p3-science/0", "/p3-science/999", "/p3-science/abc", "/p4-science/999"} {
		if code := requestScience(t, "GET", path).Code; code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, code)
		}
		if code := requestScience(t, "POST", path+"/answers").Code; code != http.StatusNotFound {
			t.Errorf("POST %s/answers = %d, want 404", path, code)
		}
	}
}
