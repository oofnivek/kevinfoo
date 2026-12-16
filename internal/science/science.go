// Package science holds the Primary Science practice papers and their answers.
package science

import "fmt"

// Topic is a group of questions on one subject.
type Topic struct {
	Name      string     `json:"name"`
	Questions []Question `json:"questions"`
}

// Question is one multiple-choice question. The answer and explanation are
// unexported so that they are never encoded into the page.
type Question struct {
	Text    string   `json:"text"`
	Options []string `json:"options"`
	answer  string
	why     string
}

// Answer is the correct letter for a question and the reason for it.
type Answer struct {
	Letter string `json:"answer"`
	Why    string `json:"why"`
}

// Paper is one practice paper. Number is also its place in the list and URL.
type Paper struct {
	Level  Level
	Number int
	Topics []Topic

	// passwordHash comes from cmd/paperpassword.
	passwordHash string
	// open papers need no password. It is set on purpose, so that a paper whose
	// hash was forgotten stays locked.
	open bool
}

// Level is a primary school year, such as 3 for Primary 3.
type Level int

// papers holds every paper, in order within each level. Add new papers here.
var papers = []Paper{
	{Level: 3, Number: 1, Topics: p3Paper1, open: true},
	{Level: 3, Number: 2, Topics: p3Paper2,
		passwordHash: "a2b2e40abce340d24cbb4ccaaad31aea4c1fc7188b7ed72c08b78aa7bf13bf7d"},
	{Level: 3, Number: 3, Topics: p3Paper3,
		passwordHash: "8af2056f2ef620d62501569c705c9ec894c08b70fa0dd11fe78629e011242559"},
	{Level: 3, Number: 4, Topics: p3Paper4,
		passwordHash: "f7cd029d97a2d96a0a7b33f5db8eca8d4d88db175c7e23736ffc69231e317443"},
	{Level: 3, Number: 5, Topics: p3Paper5,
		passwordHash: "37ef09a37d7d1575705eaae713f5e81324940138867058941a2352481be5e87c"},
	{Level: 3, Number: 6, Topics: p3Paper6,
		passwordHash: "7639ad39c8dc17b1ce8697b224e971c9c0f3043ca83032e01275327ea6045be8"},
	{Level: 3, Number: 7, Topics: p3Paper7,
		passwordHash: "c97eb57c2a21d436aa03d90178b24c7268e30389c1b06dd3b74f49f374c6d09e"},
	{Level: 3, Number: 8, Topics: p3Paper8,
		passwordHash: "ebb2319687fb2b059c478c699961d5c188d9adc2e0eb7c37bc79bcb8360cbec9"},
	{Level: 4, Number: 1, Topics: p4Paper1,
		passwordHash: "ee825fb480b0cdecf003f30cc41378262a1e28b7fdcc94c1846eb1deb6693566"},
	{Level: 4, Number: 2, Topics: p4Paper2,
		passwordHash: "35bfe3d43a2a8da88bdf60eb4f0a08024b0d369acc1275bb57f45d72847a06c1"},
	{Level: 4, Number: 3, Topics: p4Paper3,
		passwordHash: "7e2461f0f482cef03a5cfcf728380f58070297e59781c8c22fa9c565e28acdf5"},
	{Level: 4, Number: 4, Topics: p4Paper4,
		passwordHash: "8254d29b591a1fd566fff4cc168e5cad05ed18bb22f559a8951da770da5b0415"},
	{Level: 4, Number: 5, Topics: p4Paper5,
		passwordHash: "ab4bbd9a3251d192b5dab7d07ec3fc3d7b7da2b753ab2c38577337766d0427eb"},
	{Level: 4, Number: 6, Topics: p4Paper6,
		passwordHash: "eb499626a7e76be65b0f054a8e5d50a9ddc5b4d7ab6f57c007eb0154e6d99b1b"},
	{Level: 4, Number: 7, Topics: p4Paper7,
		passwordHash: "f11ba549929db0958651c59c16618f2f7bc88142c578364c0a97dfd8247fd684"},
	{Level: 4, Number: 8, Topics: p4Paper8,
		passwordHash: "f00f25d9997957a46f8e0c4bf612e63d7404e37f59ff350cbb22f457061684a5"},
	{Level: 5, Number: 1, Topics: p5Paper1,
		passwordHash: "0c004bc544d2196999eb7b1103ce5b5be2c47b84b9afefd616c4692b01a8052a"},
	{Level: 5, Number: 2, Topics: p5Paper2,
		passwordHash: "39bc853d29d938e35a517786f67eb521394bf543994a773d35ed70e3349603ae"},
	{Level: 5, Number: 3, Topics: p5Paper3,
		passwordHash: "af866e5489d100d446e73084179c1747dfe2c7c7f543fcb413e52dc54f97a0b5"},
	{Level: 5, Number: 4, Topics: p5Paper4,
		passwordHash: "9a90e61a99227a21e8ac5025d2d08e671577dd87486116aabad064b9622ff658"},
	{Level: 5, Number: 5, Topics: p5Paper5,
		passwordHash: "4d810b83d791e5479575aa3cd34a444dce475a88ae9538782637275521e5a962"},
	{Level: 5, Number: 6, Topics: p5Paper6,
		passwordHash: "9b604f91e7f914f771803d6e088b2cca33698865553ab83376b86adfffbcb200"},
	{Level: 5, Number: 7, Topics: p5Paper7,
		passwordHash: "c90bab1e9a089af98ec58998bb246deb758896cc85611095e77e93f9c6ab3570"},
	{Level: 5, Number: 8, Topics: p5Paper8,
		passwordHash: "f1c464898c5eb3c9ff0b2089a2fd3d571bd935b035078e5c88818d465371ec70"},
	{Level: 6, Number: 1, Topics: p6Paper1,
		passwordHash: "4863de32f1957ab28241031ea5cb34b4fac5d7478dcef9d962fcde86c16594e2"},
	{Level: 6, Number: 2, Topics: p6Paper2,
		passwordHash: "7fc9268f81f554cbbe8f815821bd44ae62cff478bdf3e381bf386d8f063ebd55"},
	{Level: 6, Number: 3, Topics: p6Paper3,
		passwordHash: "259b62bee8a8f614f1e5bf8af1506907b1ae0f51cf08bf4c056d78480693f45f"},
	{Level: 6, Number: 4, Topics: p6Paper4,
		passwordHash: "634fe7412a61111cdd389571e8e327254197cc92f1e0c1ffe37efc79b2b2beca"},
	{Level: 6, Number: 5, Topics: p6Paper5,
		passwordHash: "535226372608313c1d15ab5e1765f558f11d7e353dac53266fc9804b05ba047f"},
	{Level: 6, Number: 6, Topics: p6Paper6,
		passwordHash: "bf3abcc508c10e149d6ee881471977e62a215523e7f96db7d7223f4a99b3f03c"},
	{Level: 6, Number: 7, Topics: p6Paper7,
		passwordHash: "97bed616e41da46067877c53f0310eef443fb9ed3fe4fd9b12a1641228d9b5e0"},
	{Level: 6, Number: 8, Topics: p6Paper8,
		passwordHash: "6013f25e72ce03728dcebf5e805559553976d0d25359efe435065d2f41ca29af"},
}

// Levels returns every level that has papers.
func Levels() []Level {
	return []Level{3, 4, 5, 6}
}

// Path returns the URL of the level's list of papers.
func (l Level) Path() string {
	return fmt.Sprintf("/p%d-science", l)
}

// Title returns the level's name shown to the reader.
func (l Level) Title() string {
	return fmt.Sprintf("Primary %d", l)
}

// Papers returns the level's papers in order.
func (l Level) Papers() []Paper {
	var found []Paper
	for _, p := range papers {
		if p.Level == l {
			found = append(found, p)
		}
	}
	return found
}

// Find returns the level's paper with the given number.
func (l Level) Find(number int) (Paper, bool) {
	for _, p := range l.Papers() {
		if p.Number == number {
			return p, true
		}
	}
	return Paper{}, false
}

// Path returns the URL of the paper.
func (p Paper) Path() string {
	return fmt.Sprintf("%s/%d", p.Level.Path(), p.Number)
}

// Title returns the name shown to the reader.
func (p Paper) Title() string {
	return fmt.Sprintf("P%d Science Paper %d", p.Level, p.Number)
}

// Open reports whether anyone can read the paper without a password.
func (p Paper) Open() bool {
	return p.open
}

// Count returns how many questions the paper has.
func (p Paper) Count() int {
	n := 0
	for _, topic := range p.Topics {
		n += len(topic.Questions)
	}
	return n
}

// Answers returns the answers in the order the questions appear in Topics.
func (p Paper) Answers() []Answer {
	var answers []Answer
	for _, topic := range p.Topics {
		for _, q := range topic.Questions {
			answers = append(answers, Answer{Letter: q.answer, Why: q.why})
		}
	}
	return answers
}
