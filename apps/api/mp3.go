package main

import (
	"errors"
	"time"
)

// MP3の判定とdurationの計算（ADR 0017）。外部libraryを使わず、frame headerを読む。
//
// MP3 fileの並び:
//
//	[ID3v2タグ（任意）][frame][frame]…[frame][末尾タグ（任意）]
//
// 各frameの先頭4byteがheaderで、そこから「このframeの長さ」と「音の数」が分かる。
// 先頭のframeから隙間なくたどれたらMP3とみなす。

// errNotMP3 は、file内容がMP3として読めなかったことを表す
var errNotMP3 = errors.New("not an mp3")

// maxTrailingBytes は、frameが途切れた後に残ってよいbyte数（末尾タグ用、Provisional）
const maxTrailingBytes = 128 << 10 // 128KiB

type mp3Info struct {
	Duration time.Duration
	Frames   int
}

// MPEG audioのversion。headerの2bitの値そのもの
const (
	mpeg25 = 0 // MPEG-2.5
	mpeg2  = 2 // MPEG-2
	mpeg1  = 3 // MPEG-1
	// 1 は「予約（使われていない）」
)

// bitrate（kbps）。headerの4bitの値（0〜15）を番号にして引く。
// 0（free format）と15（不正）は使わないので0にしておく
var (
	bitratesMPEG1 = [16]int{0, 32, 40, 48, 56, 64, 80, 96, 112, 128, 160, 192, 224, 256, 320, 0}
	bitratesMPEG2 = [16]int{0, 8, 16, 24, 32, 40, 48, 56, 64, 80, 96, 112, 128, 144, 160, 0}
)

// sample rate（Hz）。headerの2bitの値（0〜2）を番号にして引く。3は不正
var sampleRates = map[int][3]int{
	mpeg1:  {44100, 48000, 32000},
	mpeg2:  {22050, 24000, 16000},
	mpeg25: {11025, 12000, 8000},
}

// frameHeader は、1つのframeのheaderから読み取った値
type frameHeader struct {
	version    int
	sampleRate int // Hz
	samples    int // このframeに入っている音の数
	size       int // header込みのframe全体のbyte数
}

// parseFrameHeader は4byteのheaderを読む。MP3（Layer III）のheaderでなければ ok=false
func parseFrameHeader(b []byte) (h frameHeader, ok bool) {
	if len(b) < 4 {
		return frameHeader{}, false
	}

	// 最初の11bitがすべて1（sync）。b[0]が 11111111、b[1]の上3bitが 111
	if b[0] != 0xFF || (b[1]&0xE0) != 0xE0 {
		return frameHeader{}, false
	}

	// b[1] = 111V VLLP（V=version 2bit、L=layer 2bit、P=CRCの有無）
	version := int(b[1]>>3) & 0x03
	layer := int(b[1]>>1) & 0x03
	if version == 1 || layer != 1 { // 1 = 予約、layerの1 = Layer III
		return frameHeader{}, false
	}

	// b[2] = BBBB SSPx（B=bitrate番号 4bit、S=sample rate番号 2bit、P=padding 1bit）
	bitrateIndex := int(b[2] >> 4)
	sampleRateIndex := int(b[2]>>2) & 0x03
	padding := int(b[2]>>1) & 0x01
	if sampleRateIndex == 3 {
		return frameHeader{}, false
	}

	bitrates := bitratesMPEG2
	samples := 576
	if version == mpeg1 {
		bitrates = bitratesMPEG1
		samples = 1152
	}
	bitrate := bitrates[bitrateIndex] * 1000 // bps
	if bitrate == 0 {
		return frameHeader{}, false
	}
	sampleRate := sampleRates[version][sampleRateIndex]

	// frameの長さ（byte）= 音の数 ÷ 8 × bitrate ÷ sample rate + padding
	// 例: MPEG-1、128kbps、44100Hz、paddingなし → 1152/8 × 128000 / 44100 = 417
	size := (samples * bitrate / 8 / sampleRate) + padding

	return frameHeader{version: version, sampleRate: sampleRate, samples: samples, size: size}, true
}

// skipID3v2 は、先頭のID3v2タグ（曲名などの情報）のbyte数を返す。タグがなければ0
//
//	"ID3" [version 2byte] [flags 1byte] [size 4byte]
//
// sizeは各byteの下7bitだけを使う「syncsafe」整数。headerの10byteは含まない
func skipID3v2(data []byte) int {
	if len(data) < 10 || string(data[:3]) != "ID3" {
		return 0
	}
	size := int(data[6]&0x7F)<<21 | int(data[7]&0x7F)<<14 | int(data[8]&0x7F)<<7 | int(data[9]&0x7F)
	total := 10 + size
	if data[5]&0x10 != 0 { // footerあり
		total += 10
	}
	if total > len(data) {
		return len(data)
	}
	return total
}

// parseMP3 は、dataがMP3として正しいかを確かめ、durationを返す
func parseMP3(data []byte) (mp3Info, error) {
	pos := skipID3v2(data)

	first, ok := parseFrameHeader(data[pos:])
	if !ok {
		return mp3Info{}, errNotMP3
	}

	totalSamples := 0
	frames := 0
	for {
		h, ok := parseFrameHeader(data[pos:])
		// 途中でversionやsample rateが変わるのは、MP3の続きではない
		if !ok || h.version != first.version || h.sampleRate != first.sampleRate {
			break
		}
		if pos+h.size > len(data) { // 最後のframeが途中で切れている
			break
		}
		totalSamples += h.samples
		frames++
		pos += h.size
	}

	if len(data)-pos > maxTrailingBytes {
		return mp3Info{}, errNotMP3
	}

	duration := time.Duration(totalSamples) * time.Second / time.Duration(first.sampleRate)
	return mp3Info{Duration: duration, Frames: frames}, nil
}
