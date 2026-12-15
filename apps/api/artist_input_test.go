package main

import (
	"strings"
	"testing"

	"github.com/wataruhisano/beat-room/apps/api/internal/db"
)

func validInput() artistInput {
	return artistInput{
		DisplayName: "Kenji",
		Contacts:    []contactInput{{Type: "instagram", Value: "kenji_beats"}},
	}
}

func TestValidateArtistNormalizes(t *testing.T) {
	in := artistInput{
		DisplayName: "  Kenji  ",
		Notes:       "  Drakeっぽいのが好き  ",
		Contacts: []contactInput{
			{Type: "instagram", Value: "https://www.instagram.com/Kenji_Beats/"},
			{Type: "discord", Value: "@Kenji.Prod"},
			{Type: "email", Value: " Kenji@Example.com "},
			{Type: "other", Value: "LINE: kenji"},
		},
	}

	got, errs := validateArtist(in)

	if errs != nil {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if got.DisplayName != "Kenji" || got.Notes != "Drakeっぽいのが好き" {
		t.Errorf("trim failed: %q / %q", got.DisplayName, got.Notes)
	}
	want := []validContact{
		{Type: db.ContactTypeInstagram, Value: "kenji_beats", IsPrimary: true}, // 主要の指定がなければ1件目
		{Type: db.ContactTypeDiscord, Value: "kenji.prod"},
		{Type: db.ContactTypeEmail, Value: "kenji@example.com"},
		{Type: db.ContactTypeOther, Value: "LINE: kenji"}, // Otherは大文字小文字を変えない
	}
	if len(got.Contacts) != len(want) {
		t.Fatalf("contacts = %v, want %v", got.Contacts, want)
	}
	for i := range want {
		if got.Contacts[i] != want[i] {
			t.Errorf("contacts[%d] = %+v, want %+v", i, got.Contacts[i], want[i])
		}
	}
}

func TestValidateArtistKeepsChosenPrimary(t *testing.T) {
	in := validInput()
	in.Contacts = append(in.Contacts, contactInput{Type: "discord", Value: "kenji.prod", IsPrimary: true})

	got, errs := validateArtist(in)

	if errs != nil {
		t.Fatalf("unexpected errors: %v", errs)
	}
	if got.Contacts[0].IsPrimary || !got.Contacts[1].IsPrimary {
		t.Errorf("primary = %+v, want only the second", got.Contacts)
	}
}

func TestValidateArtistRejects(t *testing.T) {
	tests := []struct {
		name   string
		modify func(*artistInput)
		field  string
		code   string
	}{
		{"empty name", func(in *artistInput) { in.DisplayName = "   " }, "display_name", "required"},
		{"long name", func(in *artistInput) { in.DisplayName = strings.Repeat("あ", 101) }, "display_name", "too_long"},
		{"long notes", func(in *artistInput) { in.Notes = strings.Repeat("a", 2001) }, "notes", "too_long"},
		{"no contacts", func(in *artistInput) { in.Contacts = nil }, "contacts", "required"},
		{"unknown type", func(in *artistInput) { in.Contacts[0].Type = "twitter" }, "contacts.0.type", "invalid"},
		{"empty value", func(in *artistInput) { in.Contacts[0].Value = " " }, "contacts.0.value", "required"},
		{"bad instagram", func(in *artistInput) { in.Contacts[0].Value = "kenji beats" }, "contacts.0.value", "invalid"},
		{"old discord tag", func(in *artistInput) {
			in.Contacts[0] = contactInput{Type: "discord", Value: "kenji#1234"}
		}, "contacts.0.value", "invalid"},
		{"bad email", func(in *artistInput) {
			in.Contacts[0] = contactInput{Type: "email", Value: "kenji@localhost"}
		}, "contacts.0.value", "invalid"},
		{"long other", func(in *artistInput) {
			in.Contacts[0] = contactInput{Type: "other", Value: strings.Repeat("a", 201)}
		}, "contacts.0.value", "too_long"},
		{"duplicate after normalizing", func(in *artistInput) {
			in.Contacts = append(in.Contacts, contactInput{Type: "instagram", Value: "@Kenji_Beats"})
		}, "contacts.1.value", "duplicate"},
		{"two primaries", func(in *artistInput) {
			in.Contacts[0].IsPrimary = true
			in.Contacts = append(in.Contacts, contactInput{Type: "discord", Value: "kenji.prod", IsPrimary: true})
		}, "contacts", "multiple_primary"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			in := validInput()
			tt.modify(&in)

			_, errs := validateArtist(in)

			if errs[tt.field] != tt.code {
				t.Errorf("errors = %v, want %s=%s", errs, tt.field, tt.code)
			}
		})
	}
}

func TestLikePattern(t *testing.T) {
	if likePattern("  ") != nil {
		t.Error("blank query should not filter")
	}
	if got := *likePattern(" ken "); got != "%ken%" {
		t.Errorf("pattern = %q", got)
	}
	if got := *likePattern(`50%_\`); got != `%50\%\_\\%` {
		t.Errorf("wildcards not escaped: %q", got)
	}
}
