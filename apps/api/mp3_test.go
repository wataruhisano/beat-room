package main

import (
	"bytes"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"
)

// makeFrame はtest用に、仕様どおりのheaderを持つ1つのframeを作る（中身は0）。
// headerの組み立てはparseFrameHeaderの逆:
//
//	b[0] = 11111111
//	b[1] = 111 VV 01 1   （VV=version、01=Layer III、1=CRCなし）
//	b[2] = BBBB SS P 0   （B=bitrate番号、S=sample rate番号、P=padding）
//	b[3] = 11000100      （mono、他は0。判定には使わない）
func makeFrame(version, bitrateIndex, sampleRateIndex, padding, size int) []byte {
	f := make([]byte, size)
	f[0] = 0xFF
	f[1] = 0xE0 | byte(version)<<3 | 0x01<<1 | 0x01
	f[2] = byte(bitrateIndex)<<4 | byte(sampleRateIndex)<<2 | byte(padding)<<1
	f[3] = 0xC4
	return f
}

// MPEG-1、128kbps（番号9）、44100Hz（番号0）、paddingなしのframe = 417byte
func frame128k() []byte { return makeFrame(mpeg1, 9, 0, 0, 417) }

func repeatFrames(frame []byte, n int) []byte {
	return bytes.Repeat(frame, n)
}

func TestParseFrameHeader(t *testing.T) {
	tests := []struct {
		name   string
		header []byte
		want   frameHeader
		wantOK bool
	}{
		{
			name:   "MPEG-1 128kbps 44100Hz",
			header: frame128k()[:4],
			want:   frameHeader{version: mpeg1, sampleRate: 44100, samples: 1152, size: 417},
			wantOK: true,
		},
		{
			name:   "padding adds one byte",
			header: makeFrame(mpeg1, 9, 0, 1, 4),
			want:   frameHeader{version: mpeg1, sampleRate: 44100, samples: 1152, size: 418},
			wantOK: true,
		},
		{
			name:   "MPEG-1 320kbps 48000Hz",
			header: makeFrame(mpeg1, 14, 1, 0, 4), // 1152/8 × 320000 / 48000 = 960
			want:   frameHeader{version: mpeg1, sampleRate: 48000, samples: 1152, size: 960},
			wantOK: true,
		},
		{
			name:   "MPEG-2 64kbps 22050Hz",
			header: makeFrame(mpeg2, 8, 0, 0, 4), // 576/8 × 64000 / 22050 = 208
			want:   frameHeader{version: mpeg2, sampleRate: 22050, samples: 576, size: 208},
			wantOK: true,
		},
		{
			name:   "MPEG-2.5 16kbps 8000Hz",
			header: makeFrame(mpeg25, 2, 2, 0, 4), // 576/8 × 16000 / 8000 = 144
			want:   frameHeader{version: mpeg25, sampleRate: 8000, samples: 576, size: 144},
			wantOK: true,
		},
		{name: "no sync", header: []byte{0xFF, 0x00, 0x90, 0xC4}},
		{name: "first byte not 0xFF", header: []byte{0xFE, 0xFB, 0x90, 0xC4}},
		{name: "reserved version", header: makeFrame(1, 9, 0, 0, 4)},
		{name: "layer II", header: []byte{0xFF, 0xFD, 0x90, 0xC4}},
		{name: "free bitrate", header: makeFrame(mpeg1, 0, 0, 0, 4)},
		{name: "bad bitrate", header: makeFrame(mpeg1, 15, 0, 0, 4)},
		{name: "bad sample rate", header: makeFrame(mpeg1, 9, 3, 0, 4)},
		{name: "too short", header: []byte{0xFF, 0xFB}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, ok := parseFrameHeader(tt.header)
			if ok != tt.wantOK {
				t.Fatalf("ok = %v, want %v", ok, tt.wantOK)
			}
			if ok && got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}

func TestSkipID3v2(t *testing.T) {
	// size 0x00 0x00 0x02 0x01 → syncsafeで 2×128 + 1 = 257。header 10byteを足して267
	tag := append([]byte{'I', 'D', '3', 4, 0, 0, 0x00, 0x00, 0x02, 0x01}, make([]byte, 257)...)

	if got := skipID3v2(append(tag, frame128k()...)); got != 267 {
		t.Errorf("with tag = %d, want 267", got)
	}
	if got := skipID3v2(frame128k()); got != 0 {
		t.Errorf("without tag = %d, want 0", got)
	}
}

func TestParseMP3Synthetic(t *testing.T) {
	// 44100Hzで1152音のframeを100個 → 115200 / 44100 秒
	want100 := time.Duration(100*1152) * time.Second / 44100

	t.Run("CBR frames", func(t *testing.T) {
		got, err := parseMP3(repeatFrames(frame128k(), 100))
		if err != nil {
			t.Fatal(err)
		}
		if got.Frames != 100 || got.Duration != want100 {
			t.Errorf("got %+v, want 100 frames, %v", got, want100)
		}
	})

	t.Run("VBR frames with different bitrates", func(t *testing.T) {
		var data []byte
		for range 50 {
			data = append(data, frame128k()...)
			data = append(data, makeFrame(mpeg1, 14, 0, 0, 1044)...) // 320kbps = 1044byte
		}
		got, err := parseMP3(data)
		if err != nil {
			t.Fatal(err)
		}
		if got.Frames != 100 || got.Duration != want100 {
			t.Errorf("got %+v", got)
		}
	})

	t.Run("ID3v2 tag before frames", func(t *testing.T) {
		tag := append([]byte{'I', 'D', '3', 4, 0, 0, 0, 0, 0, 20}, make([]byte, 20)...)
		got, err := parseMP3(append(tag, repeatFrames(frame128k(), 100)...))
		if err != nil {
			t.Fatal(err)
		}
		if got.Frames != 100 {
			t.Errorf("frames = %d, want 100", got.Frames)
		}
	})

	t.Run("small trailing tag is allowed", func(t *testing.T) {
		data := append(repeatFrames(frame128k(), 100), append([]byte("TAG"), make([]byte, 125)...)...)
		got, err := parseMP3(data)
		if err != nil {
			t.Fatal(err)
		}
		if got.Frames != 100 {
			t.Errorf("frames = %d, want 100", got.Frames)
		}
	})

	t.Run("cut off last frame is ignored", func(t *testing.T) {
		data := repeatFrames(frame128k(), 100)
		data = append(data, frame128k()[:200]...)
		got, err := parseMP3(data)
		if err != nil {
			t.Fatal(err)
		}
		if got.Frames != 100 {
			t.Errorf("frames = %d, want 100", got.Frames)
		}
	})
}

func TestParseMP3Rejects(t *testing.T) {
	tests := map[string][]byte{
		"empty":                   {},
		"text":                    []byte("hello, this is not an mp3 file at all"),
		"wav header":              append([]byte("RIFF\x24\x08\x00\x00WAVEfmt "), make([]byte, 1000)...),
		"garbage before frames":   append(make([]byte, 10), repeatFrames(frame128k(), 100)...),
		"id3 tag only":            append([]byte{'I', 'D', '3', 4, 0, 0, 0, 0, 0, 20}, make([]byte, 20)...),
		"long garbage after":      append(repeatFrames(frame128k(), 10), make([]byte, maxTrailingBytes+1)...),
		"sample rate changes":     append(repeatFrames(frame128k(), 10), repeatFrames(makeFrame(mpeg1, 9, 1, 0, 384), 400)...),
		"one header then garbage": append([]byte{0xFF, 0xFB, 0x90, 0xC4}, make([]byte, maxTrailingBytes+1000)...),
	}
	for name, data := range tests {
		t.Run(name, func(t *testing.T) {
			if _, err := parseMP3(data); !errors.Is(err, errNotMP3) {
				t.Errorf("err = %v, want errNotMP3", err)
			}
		})
	}
}

// 実際のencoder（ffmpeg + LAME）で作った約1秒のMP3。作り方は testdata/mp3/README.md
func TestParseMP3RealFiles(t *testing.T) {
	files := []string{
		"cbr128_44100.mp3", // ID3v2 + CBR
		"vbr_44100.mp3",    // VBR
		"mpeg2_22050.mp3",  // MPEG-2
		"mpeg25_8000.mp3",  // MPEG-2.5
		"id3v1_44100.mp3",  // 末尾にID3v1タグ
	}
	for _, name := range files {
		t.Run(name, func(t *testing.T) {
			data, err := os.ReadFile(filepath.Join("testdata", "mp3", name))
			if err != nil {
				t.Fatal(err)
			}
			got, err := parseMP3(data)
			if err != nil {
				t.Fatal(err)
			}
			// encoderは前後に少し無音を足すので、1秒ちょうどにはならない。
			// 8000Hzは1frameが72msと長いので、足される分も大きい
			if got.Duration < time.Second || got.Duration > 1300*time.Millisecond {
				t.Errorf("duration = %v, want about 1s", got.Duration)
			}
		})
	}
}
