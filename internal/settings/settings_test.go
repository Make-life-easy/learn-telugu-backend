package settings

import "testing"

func valid() Input {
	on := true
	return Input{LanguageMode: "mixed", TeluguLevel: "zero", ReminderTime: "20:00", TimeZone: "Asia/Kolkata", RemindersEnabled: &on}
}

func TestValidate(t *testing.T) {
	tests := []struct {
		name  string
		edit  func(*Input)
		field string // "" means valid
	}{
		{"valid", func(*Input) {}, ""},
		{"midnight", func(in *Input) { in.ReminderTime = "00:00" }, ""},
		{"last minute", func(in *Input) { in.ReminderTime = "23:59" }, ""},
		{"bad language", func(in *Input) { in.LanguageMode = "telugu" }, "languageMode"},
		{"bad level", func(in *Input) { in.TeluguLevel = "fluent" }, "teluguLevel"},
		{"hour 24", func(in *Input) { in.ReminderTime = "24:00" }, "reminderTime"},
		{"no leading zero", func(in *Input) { in.ReminderTime = "8:00" }, "reminderTime"},
		{"seconds", func(in *Input) { in.ReminderTime = "20:00:00" }, "reminderTime"},
		{"empty zone", func(in *Input) { in.TimeZone = "" }, "timeZone"},
		{"server local zone", func(in *Input) { in.TimeZone = "Local" }, "timeZone"},
		{"unknown zone", func(in *Input) { in.TimeZone = "Mars/Base" }, "timeZone"},
		{"missing reminders flag", func(in *Input) { in.RemindersEnabled = nil }, "remindersEnabled"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := valid()
			tt.edit(&in)
			fe := in.Validate()
			switch {
			case tt.field == "" && fe != nil:
				t.Fatalf("want valid, got %v", fe)
			case tt.field != "" && (fe == nil || fe.Field != tt.field):
				t.Fatalf("want error on %s, got %v", tt.field, fe)
			}
		})
	}
}
