package course

import (
	"fmt"
	"strings"
	"unicode"
)

// Problem is one validation failure, tied to a lesson file and field.
type Problem struct {
	File  string
	Field string
	Msg   string
}

func (p Problem) String() string {
	if p.Field == "" {
		return fmt.Sprintf("%s: %s", p.File, p.Msg)
	}
	return fmt.Sprintf("%s: %s: %s", p.File, p.Field, p.Msg)
}

// Validate checks a set of lessons on its own: every field is present,
// nothing is duplicated, and no word is quizzed before it is taught.
// Run it on all files (to catch problems early) and on the approved subset
// (to make sure what ships does not depend on drafts).
func Validate(lessons []Lesson) []Problem {
	v := &validator{}
	for _, l := range lessons {
		v.lesson(l)
	}
	v.crossLesson(lessons)
	return v.problems
}

// ValidateApproved checks the approved subset: it must pass Validate and the
// approved days must be 1..N with no gaps, because learners move day by day.
func ValidateApproved(lessons []Lesson) []Problem {
	approved := Approved(lessons)
	problems := Validate(approved)
	for i, l := range approved {
		if l.Day != i+1 {
			problems = append(problems, Problem{File: l.File, Field: "status",
				Msg: fmt.Sprintf("day %d is approved but day %d is not; approved days must have no gaps", l.Day, i+1)})
			break
		}
	}
	return problems
}

type validator struct{ problems []Problem }

func (v *validator) add(l Lesson, field, format string, args ...any) {
	v.problems = append(v.problems, Problem{File: l.File, Field: field, Msg: fmt.Sprintf(format, args...)})
}

func (v *validator) required(l Lesson, field, value string) {
	if strings.TrimSpace(value) == "" {
		v.add(l, field, "is required")
	}
}

func (v *validator) telugu(l Lesson, field, value string) {
	v.required(l, field, value)
	if value != "" && !hasScript(value, unicode.Telugu) {
		v.add(l, field, "must be in Telugu script, got %q", value)
	}
}

func (v *validator) hindi(l Lesson, field, value string) {
	v.required(l, field, value)
	if value != "" && !hasScript(value, unicode.Devanagari) {
		v.add(l, field, "must be in Devanagari script, got %q", value)
	}
}

func (v *validator) lesson(l Lesson) {
	if l.Day < 1 || l.Day > Days {
		v.add(l, "day", "must be between 1 and %d, got %d", Days, l.Day)
	} else if want := LevelForDay(l.Day); l.Level != want {
		v.add(l, "level", "day %d belongs to level %d, got %d", l.Day, want, l.Level)
	}
	v.required(l, "title", l.Title)
	v.required(l, "topic", l.Topic)
	switch l.Status {
	case StatusDraft, StatusReviewed, StatusApproved:
	default:
		v.add(l, "status", "must be draft, reviewed or approved, got %q", l.Status)
	}

	if len(l.Words) > 8 {
		v.add(l, "words", "at most 8 words per lesson, got %d", len(l.Words))
	}
	if len(l.Sentences) > 3 {
		v.add(l, "sentences", "at most 3 sentences per lesson, got %d", len(l.Sentences))
	}
	if len(l.Words) < 5 && len(l.Sentences) < 2 && len(l.Letters) == 0 {
		v.add(l, "", "a lesson needs 5-8 words, 2-3 sentences, or letters")
	}

	for i, w := range l.Words {
		f := fmt.Sprintf("words[%d]", i)
		v.telugu(l, f+".telugu", w.Telugu)
		v.required(l, f+".romanised", w.Romanised)
		v.hindi(l, f+".hindi", w.Hindi)
		v.required(l, f+".english", w.English)
		v.telugu(l, f+".example.telugu", w.Example.Telugu)
		v.required(l, f+".example.romanised", w.Example.Romanised)
		v.hindi(l, f+".example.hindi", w.Example.Hindi)
		v.required(l, f+".example.english", w.Example.English)
		if len(w.Distractors) != Distractors {
			v.add(l, f+".distractors", "needs exactly %d wrong options, got %d", Distractors, len(w.Distractors))
		}
		seen := map[string]bool{}
		for _, d := range w.Distractors {
			if d == w.Telugu {
				v.add(l, f+".distractors", "%q is the word itself", d)
			}
			if seen[d] {
				v.add(l, f+".distractors", "%q is listed twice", d)
			}
			seen[d] = true
		}
	}

	for i, s := range l.Sentences {
		f := fmt.Sprintf("sentences[%d]", i)
		v.telugu(l, f+".telugu", s.Telugu)
		v.required(l, f+".romanised", s.Romanised)
		v.hindi(l, f+".hindi", s.Hindi)
		v.required(l, f+".english", s.English)
		if len(s.Tokens) < 2 {
			v.add(l, f+".tokens", "needs at least 2 tokens for build-the-sentence")
		} else if got, want := strings.Join(s.Tokens, " "), stripPunct(s.Telugu); got != want {
			v.add(l, f+".tokens", "joined tokens %q do not match the sentence %q", got, want)
		}
		v.required(l, f+".blank_word", s.BlankWord)
		if s.BlankWord != "" && !contains(s.Tokens, s.BlankWord) {
			v.add(l, f+".blank_word", "%q is not one of the tokens", s.BlankWord)
		}
	}

	for i, lt := range l.Letters {
		f := fmt.Sprintf("letters[%d]", i)
		v.telugu(l, f+".telugu", lt.Telugu)
		v.required(l, f+".romanised", lt.Romanised)
	}
}

type taught struct {
	day, level int
	file       string
}

func (v *validator) crossLesson(lessons []Lesson) {
	days := map[int]string{}
	words := map[string]taught{}
	letters := map[string]string{}
	for _, l := range lessons {
		if prev, ok := days[l.Day]; ok {
			v.add(l, "day", "day %d is also defined in %s", l.Day, prev)
		}
		days[l.Day] = l.File
		for i, w := range l.Words {
			if prev, ok := words[w.Telugu]; ok {
				v.add(l, fmt.Sprintf("words[%d].telugu", i), "%q is already taught on day %d (%s)", w.Telugu, prev.day, prev.file)
				continue
			}
			words[w.Telugu] = taught{day: l.Day, level: l.Level, file: l.File}
		}
		for i, lt := range l.Letters {
			if prev, ok := letters[lt.Telugu]; ok {
				v.add(l, fmt.Sprintf("letters[%d].telugu", i), "%q is already taught in %s", lt.Telugu, prev)
				continue
			}
			letters[lt.Telugu] = l.File
		}
	}

	// Quiz references: options and blanks must use words taught on or
	// before this day; distractors also from the same level.
	for _, l := range lessons {
		for i, w := range l.Words {
			for _, d := range w.Distractors {
				t, ok := words[d]
				switch {
				case !ok:
					v.add(l, fmt.Sprintf("words[%d].distractors", i), "%q is not a taught word", d)
				case t.day > l.Day:
					v.add(l, fmt.Sprintf("words[%d].distractors", i), "%q is taught later, on day %d", d, t.day)
				case t.level != l.Level:
					v.add(l, fmt.Sprintf("words[%d].distractors", i), "%q is from level %d, not level %d", d, t.level, l.Level)
				}
			}
		}
		for i, s := range l.Sentences {
			if s.BlankWord == "" {
				continue
			}
			t, ok := words[s.BlankWord]
			switch {
			case !ok:
				v.add(l, fmt.Sprintf("sentences[%d].blank_word", i), "%q is not a taught word", s.BlankWord)
			case t.day > l.Day:
				v.add(l, fmt.Sprintf("sentences[%d].blank_word", i), "%q is taught later, on day %d", s.BlankWord, t.day)
			}
		}
	}
}

func hasScript(s string, script *unicode.RangeTable) bool {
	for _, r := range s {
		if unicode.Is(script, r) {
			return true
		}
	}
	return false
}

// stripPunct removes sentence punctuation and collapses spaces, so tokens
// can be compared with the written sentence.
func stripPunct(s string) string {
	s = strings.Map(func(r rune) rune {
		if strings.ContainsRune(".,?!;:।॥\"'", r) {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

func contains(xs []string, x string) bool {
	for _, y := range xs {
		if y == x {
			return true
		}
	}
	return false
}
