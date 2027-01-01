# MP3 test fixtures

`mp3_test.go`の`TestParseMP3RealFiles`で使う、実際のencoder（ffmpeg 8.0 + LAME）で作った約1秒のMP3です。440Hzのsine波だけで、著作物は含みません。

作り直す場合は、このdirectoryで次を実行します。

```bash
F="docker run --rm --user $(id -u):$(id -g) -v $PWD:/out -w /out mwader/static-ffmpeg:8.0 -hide_banner -loglevel error -y"
$F -f lavfi -i sine=frequency=440:duration=1:sample_rate=44100 -c:a libmp3lame -b:a 128k -metadata title=test cbr128_44100.mp3
$F -f lavfi -i sine=frequency=440:duration=1:sample_rate=44100 -c:a libmp3lame -q:a 2 vbr_44100.mp3
$F -f lavfi -i sine=frequency=440:duration=1:sample_rate=22050 -c:a libmp3lame -b:a 64k mpeg2_22050.mp3
$F -f lavfi -i sine=frequency=440:duration=1:sample_rate=8000 -c:a libmp3lame -b:a 16k mpeg25_8000.mp3
$F -f lavfi -i sine=frequency=440:duration=1:sample_rate=44100 -c:a libmp3lame -b:a 128k -write_id3v1 1 -metadata title=test id3v1_44100.mp3
```
