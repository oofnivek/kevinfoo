package server

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"bookmarks/internal/science"
	"bookmarks/internal/web"
)

var testLock = paperLock{secret: "test"}

// requestScience sends a request from a browser that has unlocked the papers
// given in unlocked.
func requestScience(t *testing.T, method, path string, unlocked ...science.Paper) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, nil)
	for _, p := range unlocked {
		rec := httptest.NewRecorder()
		testLock.unlock(rec, req, p)
		req.AddCookie(rec.Result().Cookies()[0])
	}
	renderer, err := web.NewRenderer()
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	open := func(h http.Handler) http.Handler { return h }
	handleScience(mux, renderer, testLock, open, slog.Default())
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	return rec
}

func allPapers() []science.Paper {
	var papers []science.Paper
	for _, level := range science.Levels() {
		papers = append(papers, level.Papers()...)
	}
	return papers
}

func TestScienceHomeLinksToEveryLevel(t *testing.T) {
	rec := requestScience(t, "GET", "/science")
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", rec.Code)
	}
	for _, level := range science.Levels() {
		body := rec.Body.String()
		if !strings.Contains(body, fmt.Sprintf(`href="%s"`, level.Path())) || !strings.Contains(body, level.Title()) {
			t.Errorf("the menu does not link to %s", level.Title())
		}
	}
}

func TestScienceListsLinkToTheirOwnPapers(t *testing.T) {
	for _, level := range science.Levels() {
		body := requestScience(t, "GET", level.Path()).Body.String()
		for _, p := range allPapers() {
			linked := strings.Contains(body, fmt.Sprintf(`href="%s"`, p.Path()))
			if want := p.Level == level; linked != want {
				t.Errorf("%s links to %s = %t, want %t", level.Path(), p.Title(), linked, want)
			}
		}
	}
}

func TestSciencePapersDoNotContainAnswers(t *testing.T) {
	for _, p := range allPapers() {
		body := requestScience(t, "GET", p.Path(), p).Body.String()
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
		"/p3-science/5": "CDCBDDAABABCCDBDBACDABBAC",
		"/p3-science/6": "CCABDAADADBABDBBACDACCDBC",
		"/p3-science/7": "DDAADDBACCBDBCAABDCDBBACC",
		"/p3-science/8": "CDABBCDBDABADCACAABDDCCDB",
		"/p4-science/1": "CADBBDACBDCABDCADBCABDCAC",
		"/p4-science/2": "ACDBCBDACADBCADBCDABCADBA",
		"/p4-science/3": "BDACDCABDBACDBADBCCABDACD",
		"/p4-science/4": "DACBADCBACBDACBCADBDACBDC",
		"/p4-science/5": "ACBCCADACBDABABBDACDBBDDC",
		"/p4-science/6": "CDBABACBBCCDDAABDDABACCDC",
		"/p4-science/7": "ACDCDBBAABBCADDADBBACCACD",
		"/p4-science/8": "CADAADBBABCBCABDDCDCDCCAB",
		"/p5-science/1": "DBADCCACDADBBABAABDCBDCBC",
		"/p5-science/2": "DBDBACDBCABCABACDAADCCADB",
		"/p5-science/3": "BACCAABBDDADABDBACDDCBCBC",
		"/p5-science/4": "CCBBCABBADDBDDCAACDCADBBA",
		"/p5-science/5": "CDCDDBABABCADBCCDBBDCAACA",
		"/p5-science/6": "DCDADCDCABCBAABCDCBDAABBC",
		"/p5-science/7": "CDCBDBDCBDAADABACACAADBCB",
		"/p5-science/8": "BDCBCABBAACDBABCCADADDBCD",
		"/p6-science/1": "BACCDAADCBDBDCBBDDAADACBC",
		"/p6-science/2": "DABCCDBDCABACCACDBDDABABA",
		"/p6-science/3": "CADABCCADDBAACCBADCBABDDB",
		"/p6-science/4": "CBBACDADBDABAACDDABDCBBCC",
		"/p6-science/5": "CCBBABDBBADCADBDAABCACCDD",
		"/p6-science/6": "CCBACCADBDABABBADBCCDADAD",
		"/p6-science/7": "ACCDBCBAADABDDBDBCCDACBAB",
		"/p6-science/8": "DBBCCBDBADCAABAACDCADDCBD",
	}
	for _, p := range allPapers() {
		rec := requestScience(t, "POST", p.Path()+"/answers", p)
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
	for _, path := range []string{"/p3-science/0", "/p3-science/999", "/p3-science/abc", "/p4-science/999", "/p5-science/999", "/p6-science/999"} {
		if code := requestScience(t, "GET", path).Code; code != http.StatusNotFound {
			t.Errorf("GET %s = %d, want 404", path, code)
		}
		if code := requestScience(t, "POST", path+"/answers").Code; code != http.StatusNotFound {
			t.Errorf("POST %s/answers = %d, want 404", path, code)
		}
	}
}

func TestOnlyP3Papers1To3AreOpen(t *testing.T) {
	for _, p := range allPapers() {
		if want := p.Level == 3 && p.Number <= 3; p.Open() != want {
			t.Errorf("%s open = %t, want %t", p.Title(), p.Open(), want)
		}
	}
}

func TestOpenPaperNeedsNoPassword(t *testing.T) {
	body := requestScience(t, "GET", "/p3-science/1").Body.String()
	if !strings.Contains(body, allPapers()[0].Topics[0].Questions[0].Text) {
		t.Error("the open paper does not show its questions")
	}
	if code := requestScience(t, "POST", "/p3-science/1/answers").Code; code != http.StatusOK {
		t.Errorf("answers = %d, want 200", code)
	}
}

func TestLockedPapersShowNeitherQuestionsNorAnswers(t *testing.T) {
	papers := allPapers()
	for i, p := range papers {
		if p.Open() {
			continue
		}
		other := papers[(i+1)%len(papers)]
		for name, unlocked := range map[string][]science.Paper{"no password": nil, "another paper's password": {other}} {
			body := requestScience(t, "GET", p.Path(), unlocked...).Body.String()
			if !strings.Contains(body, "This paper is locked") || strings.Contains(body, p.Topics[0].Questions[0].Text) {
				t.Errorf("%s is not locked with %s", p.Title(), name)
			}
			if code := requestScience(t, "POST", p.Path()+"/answers", unlocked...).Code; code != http.StatusForbidden {
				t.Errorf("%s answers with %s = %d, want 403", p.Title(), name, code)
			}
		}
	}
}

func TestUnlockRejectsWrongPassword(t *testing.T) {
	rec := requestScience(t, "POST", "/p3-science/4/unlock")
	if rec.Code != http.StatusUnauthorized || len(rec.Result().Cookies()) != 0 {
		t.Errorf("status = %d with %d cookies, want 401 and none", rec.Code, len(rec.Result().Cookies()))
	}
}

func TestPaperCookieCannotBeExtendedOrReusedAfterExpiry(t *testing.T) {
	p := allPapers()[3] // the first three papers are open
	expired := strconv.FormatInt(time.Now().Add(-time.Minute).Unix(), 10)
	later := strconv.FormatInt(time.Now().Add(time.Hour).Unix(), 10)
	for name, value := range map[string]string{
		"expired":  expired + "." + testLock.sign(p, expired),
		"extended": later + "." + testLock.sign(p, expired),
		"garbage":  "x",
	} {
		req := httptest.NewRequest("GET", p.Path(), nil)
		req.AddCookie(&http.Cookie{Name: paperCookie, Value: value})
		if testLock.unlocked(req, p) {
			t.Errorf("%s cookie unlocks the paper", name)
		}
	}
}
