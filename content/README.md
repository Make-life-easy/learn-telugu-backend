# Course content

One YAML file per lesson, for example `level1/day001.yaml`. Only lessons with `status: approved` are loaded into the database; drafts never ship.

## Workflow

1. The owner approves the course map (day, level, topic, grammar point).
2. AI drafts lessons into these files with `status: draft`.
3. The Telugu reviewer corrects them and sets `status: reviewed`, then `approved`.
4. `make course-check` validates every file (CI runs it on each pull request).
5. `make course-load` loads approved lessons into the database. Fixes after release: edit the file and load again; no app update needed.

## Format

```yaml
day: 1                 # 1-120
level: 1               # days 1-30 = level 1, 31-60 = 2, 61-90 = 3, 91-120 = 4
title: Family
topic: family
grammar: "possessive మా (our/my)"
status: draft          # draft | reviewed | approved

words:                 # 5-8 words, or use sentences / letters
  - telugu: అమ్మ
    romanised: amma
    hindi: माँ
    english: mother
    example:
      telugu: ఇది మా అమ్మ.
      romanised: idi maa amma
      hindi: यह मेरी माँ है
      english: This is my mother
    distractors: [నాన్న, అన్న, అక్క]   # 3 wrong options: words from the same level, taught on or before this day
    audio_url: ""                     # optional; v1 uses phone text-to-speech

sentences:             # 2-3 sentences
  - telugu: ఇది మా అమ్మ.
    romanised: idi maa amma
    hindi: यह मेरी माँ है
    english: This is my mother
    tokens: [ఇది, మా, అమ్మ]            # build-the-sentence order; must match the sentence without punctuation
    blank_word: అమ్మ                   # fill-in-the-blank target; a word taught on or before this day

letters:               # for letter recognition lessons
  - telugu: అ
    romanised: a
    hint: short a, as in "about"
```

The example above shows the format only; its Telugu has not been reviewed.

## Checks

- No missing fields; Telugu fields are in Telugu script and Hindi fields in Devanagari.
- No word or letter taught twice; no duplicate day; level matches day.
- No word used in a quiz (distractor or blank) before it is taught.
- Approved days run 1..N without gaps, and approved lessons do not depend on drafts.
- Unknown field names (typos) are errors.
