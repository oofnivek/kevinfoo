// Package science holds the P3 Science practice papers and their answers.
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
	Number int
	Topics []Topic
}

// papers holds every paper in order. Add new papers to the end.
var papers = []Paper{
	{Number: 1, Topics: paper1},
	{Number: 2, Topics: paper2},
	{Number: 3, Topics: paper3},
	{Number: 4, Topics: paper4},
}

// Papers returns every paper in order.
func Papers() []Paper {
	return papers
}

// Find returns the paper with the given number.
func Find(number int) (Paper, bool) {
	for _, p := range papers {
		if p.Number == number {
			return p, true
		}
	}
	return Paper{}, false
}

// Title returns the name shown to the reader.
func (p Paper) Title() string {
	return fmt.Sprintf("P3 Science Paper %d", p.Number)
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
