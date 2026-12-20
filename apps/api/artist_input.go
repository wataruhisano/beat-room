package main

import (
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/wataruhisano/beat-room/apps/api/internal/db"
)

// artistInput はArtistの作成・編集で受け取るJSON（ADR 0016）
type artistInput struct {
	DisplayName string         `json:"display_name"`
	Notes       string         `json:"notes"`
	Contacts    []contactInput `json:"contacts"`
}

type contactInput struct {
	Type      string `json:"type"`
	Value     string `json:"value"`
	IsPrimary bool   `json:"is_primary"`
}

// validArtist は検証と正規化が済んだ入力。storeはこれだけを受け取る
type validArtist struct {
	DisplayName string
	Notes       string
	Contacts    []validContact
}

type validContact struct {
	Type      db.ContactType
	Value     string
	IsPrimary bool
}

// fieldErrors は「どの項目が、なぜだめか」。400のbodyとして返す
// 例: {"display_name": "required", "contacts.1.value": "invalid"}
type fieldErrors map[string]string

const (
	maxDisplayName = 100
	maxNotes       = 2000
)

var (
	instagramHandle = regexp.MustCompile(`^[a-z0-9._]{1,30}$`)
	discordUsername = regexp.MustCompile(`^[a-z0-9._]{2,32}$`)
)

// validateArtist は入力を検証し、保存できる形に正規化する（USER_FLOWS Flow D）。
// 問題があれば、項目ごとの理由を返す。
func validateArtist(in artistInput) (validArtist, fieldErrors) {
	errs := fieldErrors{}
	out := validArtist{
		DisplayName: strings.TrimSpace(in.DisplayName),
		Notes:       strings.TrimSpace(in.Notes),
	}

	switch n := utf8.RuneCountInString(out.DisplayName); {
	case n == 0:
		errs["display_name"] = "required"
	case n > maxDisplayName:
		errs["display_name"] = "too_long"
	}
	if utf8.RuneCountInString(out.Notes) > maxNotes {
		errs["notes"] = "too_long"
	}

	if len(in.Contacts) == 0 {
		errs["contacts"] = "required"
	}

	primaries := 0
	seen := map[validContact]bool{}
	for i, c := range in.Contacts {
		key := "contacts." + strconv.Itoa(i)
		v, reason := normalizeContact(c)
		if reason.code != "" {
			errs[key+"."+reason.field] = reason.code
			continue
		}
		// 重複判定は主要かどうかを除いた「種類と値」で行う
		dupKey := validContact{Type: v.Type, Value: v.Value}
		if seen[dupKey] {
			errs[key+".value"] = "duplicate"
			continue
		}
		seen[dupKey] = true
		if v.IsPrimary {
			primaries++
		}
		out.Contacts = append(out.Contacts, v)
	}

	// 主要連絡先はちょうど1件。1件も指定がなければ、1件目を主要にする（ADR 0016）
	if len(errs) == 0 {
		switch {
		case primaries == 0:
			out.Contacts[0].IsPrimary = true
		case primaries > 1:
			errs["contacts"] = "multiple_primary"
		}
	}

	if len(errs) > 0 {
		return validArtist{}, errs
	}
	return out, nil
}

type contactProblem struct {
	field string // "type" または "value"
	code  string
}

// normalizeContact は種類ごとに値を正規化し、形式を確かめる。
// 問題がなければ空のcontactProblemを返す。
func normalizeContact(c contactInput) (validContact, contactProblem) {
	value := strings.TrimSpace(c.Value)
	if value == "" {
		return validContact{}, contactProblem{"value", "required"}
	}

	switch db.ContactType(c.Type) {
	case db.ContactTypeInstagram:
		handle := strings.ToLower(instagramHandleFrom(value))
		if !instagramHandle.MatchString(handle) {
			return validContact{}, contactProblem{"value", "invalid"}
		}
		return validContact{Type: db.ContactTypeInstagram, Value: handle, IsPrimary: c.IsPrimary}, contactProblem{}

	case db.ContactTypeDiscord:
		name := strings.ToLower(strings.TrimPrefix(value, "@"))
		if !discordUsername.MatchString(name) {
			return validContact{}, contactProblem{"value", "invalid"}
		}
		return validContact{Type: db.ContactTypeDiscord, Value: name, IsPrimary: c.IsPrimary}, contactProblem{}

	case db.ContactTypeEmail:
		email := strings.ToLower(value)
		addr, err := mail.ParseAddress(email)
		// "Name <a@b>"のような形は受け付けず、アドレスだけを許可する
		if err != nil || addr.Address != email || !strings.Contains(email[strings.LastIndex(email, "@")+1:], ".") || len(email) > 254 {
			return validContact{}, contactProblem{"value", "invalid"}
		}
		return validContact{Type: db.ContactTypeEmail, Value: email, IsPrimary: c.IsPrimary}, contactProblem{}

	case db.ContactTypeOther:
		if utf8.RuneCountInString(value) > 200 {
			return validContact{}, contactProblem{"value", "too_long"}
		}
		return validContact{Type: db.ContactTypeOther, Value: value, IsPrimary: c.IsPrimary}, contactProblem{}
	}

	return validContact{}, contactProblem{"type", "invalid"}
}

// instagramHandleFrom は "@name" や "https://www.instagram.com/name/" からhandleだけを取り出す
func instagramHandleFrom(value string) string {
	v := strings.TrimPrefix(value, "@")
	if !strings.Contains(v, "instagram.com") {
		return v
	}
	if !strings.Contains(v, "://") {
		v = "https://" + v
	}
	u, err := url.Parse(v)
	if err != nil {
		return value
	}
	host := strings.TrimPrefix(strings.ToLower(u.Hostname()), "www.")
	if host != "instagram.com" {
		return value
	}
	return strings.Trim(u.Path, "/")
}
