package course

import (
	"strings"
	"testing"
	"testing/fstest"
)

// Test fixtures only. This Telugu is not reviewed course content.
func word(te, ro, hi, en string, distractors ...string) Word {
	return Word{
		Telugu: te, Romanised: ro, Hindi: hi, English: en,
		Example: Example{
			Telugu:    "ఇది " + te,
			Romanised: "idi " + ro,
			Hindi:     "यह " + hi + " है",
			English:   "This is " + en,
		},
		Distractors: distractors,
	}
}

func validCourse() []Lesson {
	return []Lesson{
		{
			Day: 1, Level: 1, Title: "Family", Topic: "family", Status: StatusApproved, File: "day001.yaml",
			Words: []Word{
				word("అమ్మ", "amma", "माँ", "mother", "నాన్న", "అన్న", "అక్క"),
				word("నాన్న", "naanna", "पिता", "father", "అమ్మ", "అన్న", "అక్క"),
				word("అన్న", "anna", "बड़ा भाई", "elder brother", "అమ్మ", "నాన్న", "అక్క"),
				word("అక్క", "akka", "बड़ी बहन", "elder sister", "అమ్మ", "నాన్న", "అన్న"),
				word("తమ్ముడు", "tammudu", "छोटा भाई", "younger brother", "అమ్మ", "నాన్న", "అన్న"),
			},
		},
		{
			Day: 2, Level: 1, Title: "This is my...", Topic: "family", Status: StatusApproved, File: "day002.yaml",
			Sentences: []Sentence{
				{Telugu: "ఇది మా అమ్మ.", Romanised: "idi maa amma", Hindi: "यह मेरी माँ है", English: "This is my mother",
					Tokens: []string{"ఇది", "మా", "అమ్మ"}, BlankWord: "అమ్మ"},
				{Telugu: "ఇది మా నాన్న.", Romanised: "idi maa naanna", Hindi: "यह मेरे पिता हैं", English: "This is my father",
					Tokens: []string{"ఇది", "మా", "నాన్న"}, BlankWord: "నాన్న"},
			},
		},
	}
}

func TestValidateAcceptsValidCourse(t *testing.T) {
	if ps := Validate(validCourse()); len(ps) != 0 {
		t.Fatalf("unexpected problems: %v", ps)
	}
	if ps := ValidateApproved(validCourse()); len(ps) != 0 {
		t.Fatalf("unexpected problems: %v", ps)
	}
}

func TestValidateFindsProblems(t *testing.T) {
	tests := []struct {
		name   string
		mutate func(c []Lesson) []Lesson
		want   string // substring of one reported problem
	}{
		{"missing title", func(c []Lesson) []Lesson { c[0].Title = ""; return c }, "title: is required"},
		{"bad status", func(c []Lesson) []Lesson { c[0].Status = "done"; return c }, "must be draft, reviewed or approved"},
		{"day out of range", func(c []Lesson) []Lesson { c[1].Day = 121; return c }, "must be between 1 and 120"},
		{"wrong level for day", func(c []Lesson) []Lesson { c[1].Level = 2; return c }, "day 2 belongs to level 1"},
		{"duplicate day", func(c []Lesson) []Lesson { c[1].Day = 1; return c }, "day 1 is also defined"},
		{"empty lesson", func(c []Lesson) []Lesson { c[1].Sentences = c[1].Sentences[:1]; return c }, "needs 5-8 words, 2-3 sentences"},
		{"too many words", func(c []Lesson) []Lesson {
			for i := 0; i < 4; i++ {
				c[0].Words = append(c[0].Words, c[0].Words[0])
			}
			return c
		}, "at most 8 words"},
		{"missing hindi", func(c []Lesson) []Lesson { c[0].Words[0].Hindi = ""; return c }, "words[0].hindi: is required"},
		{"hindi not in Devanagari", func(c []Lesson) []Lesson { c[0].Words[0].Hindi = "maa"; return c }, "must be in Devanagari"},
		{"telugu not in Telugu script", func(c []Lesson) []Lesson { c[0].Words[0].Telugu = "amma"; return c }, "must be in Telugu script"},
		{"missing example", func(c []Lesson) []Lesson { c[0].Words[1].Example.English = ""; return c }, "words[1].example.english: is required"},
		{"two distractors", func(c []Lesson) []Lesson { c[0].Words[0].Distractors = c[0].Words[0].Distractors[:2]; return c }, "exactly 3 wrong options"},
		{"distractor is the word", func(c []Lesson) []Lesson { c[0].Words[0].Distractors[0] = "అమ్మ"; return c }, "is the word itself"},
		{"distractor repeated", func(c []Lesson) []Lesson { c[0].Words[0].Distractors[1] = "నాన్న"; return c }, "listed twice"},
		{"distractor never taught", func(c []Lesson) []Lesson { c[0].Words[0].Distractors[0] = "చెల్లి"; return c }, "is not a taught word"},
		{"distractor taught later", func(c []Lesson) []Lesson {
			c = append(c, Lesson{Day: 3, Level: 1, Title: "t", Topic: "t", Status: StatusApproved, File: "day003.yaml",
				Words: []Word{
					word("చెల్లి", "chelli", "छोटी बहन", "younger sister", "అమ్మ", "నాన్న", "అన్న"),
					word("ఒకటి", "okati", "एक", "one", "అమ్మ", "నాన్న", "అన్న"),
					word("రెండు", "rendu", "दो", "two", "అమ్మ", "నాన్న", "అన్న"),
					word("మూడు", "moodu", "तीन", "three", "అమ్మ", "నాన్న", "అన్న"),
					word("నాలుగు", "naalugu", "चार", "four", "అమ్మ", "నాన్న", "అన్న"),
				}})
			c[0].Words[0].Distractors[0] = "చెల్లి"
			return c
		}, "is taught later, on day 3"},
		{"word taught twice", func(c []Lesson) []Lesson { c[0].Words[4] = c[0].Words[0]; return c }, "is already taught on day 1"},
		{"blank word not a token", func(c []Lesson) []Lesson { c[1].Sentences[0].BlankWord = "నాన్న"; return c }, "is not one of the tokens"},
		{"blank word never taught", func(c []Lesson) []Lesson { c[1].Sentences[0].BlankWord = "మా"; return c }, "\"మా\" is not a taught word"},
		{"tokens do not match sentence", func(c []Lesson) []Lesson {
			c[1].Sentences[0].Tokens = []string{"మా", "ఇది", "అమ్మ"}
			return c
		}, "do not match the sentence"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ps := Validate(tt.mutate(validCourse()))
			for _, p := range ps {
				if strings.Contains(p.String(), tt.want) {
					return
				}
			}
			t.Fatalf("no problem containing %q; got %v", tt.want, ps)
		})
	}
}

func TestValidateApprovedNeedsNoGaps(t *testing.T) {
	c := validCourse()
	c[0].Status = StatusReviewed // day 1 not approved, day 2 approved
	c[1].Sentences[0].BlankWord = "ఇది"
	c[1].Sentences[1].BlankWord = "ఇది"
	ps := ValidateApproved(c)
	found := false
	for _, p := range ps {
		if strings.Contains(p.Msg, "approved days must have no gaps") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected a gap problem, got %v", ps)
	}
}

// An approved lesson must not lean on a draft one: day 2 quizzes a word
// that only day 1 teaches, and day 1 is still a draft.
func TestValidateApprovedIgnoresDrafts(t *testing.T) {
	c := validCourse()
	c[0].Status = StatusDraft
	ps := ValidateApproved(c)
	found := false
	for _, p := range ps {
		if strings.Contains(p.String(), "is not a taught word") {
			found = true
		}
	}
	if !found {
		t.Fatalf("expected the approved day 2 to fail without draft day 1, got %v", ps)
	}
}

func TestReadDir(t *testing.T) {
	fsys := fstest.MapFS{
		"level1/day002.yaml": {Data: []byte(`
day: 2
level: 1
title: Two
topic: t
status: draft
letters:
  - telugu: అ
    romanised: a
`)},
		"level1/day001.yaml": {Data: []byte(`
day: 1
level: 1
title: One
topic: t
grammar: none
status: approved
letters:
  - telugu: ఆ
    romanised: aa
    hint: long a
`)},
		"README.md": {Data: []byte("ignored")},
	}
	lessons, err := ReadDir(fsys, ".")
	if err != nil {
		t.Fatal(err)
	}
	if len(lessons) != 2 || lessons[0].Day != 1 || lessons[1].Day != 2 {
		t.Fatalf("expected days 1,2 in order, got %+v", lessons)
	}
	if lessons[0].Letters[0].Hint != "long a" || lessons[0].File != "level1/day001.yaml" {
		t.Fatalf("fields not read: %+v", lessons[0])
	}
	if got := Approved(lessons); len(got) != 1 || got[0].Day != 1 {
		t.Fatalf("Approved: got %+v", got)
	}
}

func TestReadDirRejectsUnknownFields(t *testing.T) {
	fsys := fstest.MapFS{"day001.yaml": {Data: []byte("day: 1\nlevel: 1\ntitel: typo\n")}}
	if _, err := ReadDir(fsys, "."); err == nil || !strings.Contains(err.Error(), "titel") {
		t.Fatalf("expected an unknown-field error naming titel, got %v", err)
	}
}
