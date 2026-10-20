// Package course reads the reviewed lesson files, validates them and loads
// approved lessons into PostgreSQL. See content/README.md for the format.
package course

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

const (
	StatusDraft    = "draft"
	StatusReviewed = "reviewed"
	StatusApproved = "approved"

	Days        = 120
	DaysPerLvl  = 30
	Distractors = 3
)

type Lesson struct {
	Day       int        `yaml:"day"`
	Level     int        `yaml:"level"`
	Title     string     `yaml:"title"`
	Topic     string     `yaml:"topic"`
	Grammar   string     `yaml:"grammar"`
	Status    string     `yaml:"status"`
	Words     []Word     `yaml:"words"`
	Sentences []Sentence `yaml:"sentences"`
	Letters   []Letter   `yaml:"letters"`

	File string `yaml:"-"` // source file, for error messages
}

type Word struct {
	Telugu      string   `yaml:"telugu"`
	Romanised   string   `yaml:"romanised"`
	Hindi       string   `yaml:"hindi"`
	English     string   `yaml:"english"`
	Example     Example  `yaml:"example"`
	Distractors []string `yaml:"distractors"`
	AudioURL    string   `yaml:"audio_url"`
}

type Example struct {
	Telugu    string `yaml:"telugu"`
	Romanised string `yaml:"romanised"`
	Hindi     string `yaml:"hindi"`
	English   string `yaml:"english"`
}

type Sentence struct {
	Telugu    string   `yaml:"telugu"`
	Romanised string   `yaml:"romanised"`
	Hindi     string   `yaml:"hindi"`
	English   string   `yaml:"english"`
	Tokens    []string `yaml:"tokens"`     // build-the-sentence order
	BlankWord string   `yaml:"blank_word"` // fill-in-the-blank target
	AudioURL  string   `yaml:"audio_url"`
}

type Letter struct {
	Telugu    string `yaml:"telugu"`
	Romanised string `yaml:"romanised"`
	Hint      string `yaml:"hint"`
	AudioURL  string `yaml:"audio_url"`
}

// ReadDir parses every *.yaml file under dir in fsys, sorted by day.
// Unknown fields are errors, so a typo in a field name is caught.
func ReadDir(fsys fs.FS, dir string) ([]Lesson, error) {
	var lessons []Lesson
	var errs []error
	err := fs.WalkDir(fsys, dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() || (path.Ext(p) != ".yaml" && path.Ext(p) != ".yml") {
			return nil
		}
		b, err := fs.ReadFile(fsys, p)
		if err != nil {
			return err
		}
		l, err := parse(b)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", p, err))
			return nil
		}
		l.File = p
		lessons = append(lessons, l)
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(errs) > 0 {
		return nil, errors.Join(errs...)
	}
	sort.SliceStable(lessons, func(i, j int) bool { return lessons[i].Day < lessons[j].Day })
	return lessons, nil
}

func parse(b []byte) (Lesson, error) {
	dec := yaml.NewDecoder(bytes.NewReader(b))
	dec.KnownFields(true)
	var l Lesson
	if err := dec.Decode(&l); err != nil {
		if errors.Is(err, io.EOF) {
			return l, errors.New("empty file")
		}
		return l, err
	}
	l.Status = strings.TrimSpace(l.Status)
	return l, nil
}

// Approved returns the lessons that may ship.
func Approved(lessons []Lesson) []Lesson {
	var out []Lesson
	for _, l := range lessons {
		if l.Status == StatusApproved {
			out = append(out, l)
		}
	}
	return out
}

// LevelForDay is the level a day belongs to: days 1-30 are level 1, and so on.
func LevelForDay(day int) int { return (day-1)/DaysPerLvl + 1 }
