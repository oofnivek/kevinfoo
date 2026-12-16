// Package science holds the P3 Science practice paper and its answers.
package science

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

// Paper returns the questions, which are safe to send to the browser.
func Paper() []Topic {
	return paper
}

// Answers returns the answers in the order the questions appear in Paper.
func Answers() []Answer {
	var answers []Answer
	for _, topic := range paper {
		for _, q := range topic.Questions {
			answers = append(answers, Answer{Letter: q.answer, Why: q.why})
		}
	}
	return answers
}
