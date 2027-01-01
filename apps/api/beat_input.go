package main

import (
	"path/filepath"
	"strconv"
	"strings"
	"unicode/utf8"
)

// Beatのtitleとmetadataの検証（ADR 0014、0017）

const (
	maxBeatTitle    = 200
	maxFilenameLen  = 255
	minBPM          = 40
	maxBPM          = 250
	defaultFilename = "upload.mp3"
)

// musicalKeys は24 keyのcanonical表記（ADR 0014）。DBのCHECK制約と同じlist
var musicalKeys = map[string]bool{
	"C": true, "C#": true, "D": true, "D#": true, "E": true, "F": true,
	"F#": true, "G": true, "G#": true, "A": true, "A#": true, "B": true,
	"Cm": true, "C#m": true, "Dm": true, "D#m": true, "Em": true, "Fm": true,
	"F#m": true, "Gm": true, "G#m": true, "Am": true, "A#m": true, "Bm": true,
}

// beatMetaInput は利用者が送ってくるtitleとmetadata。
// BPMとkeyは任意なので、nil（指定なし）を区別できるようにpointerにする
type beatMetaInput struct {
	Title      string  `json:"title"`
	BPM        *int    `json:"bpm"`
	MusicalKey *string `json:"musical_key"`
}

// validBeatMeta は検証と正規化が済んだ値。DBへそのまま渡せる形
type validBeatMeta struct {
	Title      string
	BPM        *int16
	MusicalKey *string
}

func validateBeatMeta(in beatMetaInput) (validBeatMeta, fieldErrors) {
	errs := fieldErrors{}
	out := validBeatMeta{Title: strings.TrimSpace(in.Title)}

	switch n := utf8.RuneCountInString(out.Title); {
	case n == 0:
		errs["title"] = "required"
	case n > maxBeatTitle:
		errs["title"] = "too_long"
	}

	if in.BPM != nil {
		if *in.BPM < minBPM || *in.BPM > maxBPM {
			errs["bpm"] = "invalid"
		} else {
			bpm := int16(*in.BPM)
			out.BPM = &bpm
		}
	}

	if in.MusicalKey != nil && *in.MusicalKey != "" {
		if !musicalKeys[*in.MusicalKey] {
			errs["musical_key"] = "invalid"
		} else {
			key := *in.MusicalKey
			out.MusicalKey = &key
		}
	}

	if len(errs) > 0 {
		return validBeatMeta{}, errs
	}
	return out, nil
}

// validateUploadMeta はmultipartのform（すべて文字列）のtitleとmetadataを検証する。
// BPMが数字でなくても、他の欄の検証は続けて、問題をまとめて返す
func validateUploadMeta(title, bpm, key string) (validBeatMeta, fieldErrors) {
	in := beatMetaInput{Title: title}
	bpmInvalid := false
	if s := strings.TrimSpace(bpm); s != "" {
		n, err := strconv.Atoi(s)
		if err != nil {
			bpmInvalid = true
		} else {
			in.BPM = &n
		}
	}
	if s := strings.TrimSpace(key); s != "" {
		in.MusicalKey = &s
	}

	meta, errs := validateBeatMeta(in)
	if bpmInvalid {
		if errs == nil {
			errs = fieldErrors{}
		}
		errs["bpm"] = "invalid"
	}
	if errs != nil {
		return validBeatMeta{}, errs
	}
	return meta, nil
}

// cleanFilename は利用者のfile名を保存用に整える（ADR 0017）。
// directory部分を除き、255文字までに切り詰める。keyには使わず、表示用に残すだけ
func cleanFilename(name string) string {
	name = filepath.Base(strings.ReplaceAll(name, "\\", "/"))
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == "/" {
		return defaultFilename
	}
	if utf8.RuneCountInString(name) > maxFilenameLen {
		name = string([]rune(name)[:maxFilenameLen])
	}
	return name
}
