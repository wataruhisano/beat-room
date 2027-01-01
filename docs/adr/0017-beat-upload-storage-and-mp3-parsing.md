# ADR 0017: Beatのuploadは保存成功後にDBへ登録し、MP3は自前のframe解析で検証する

- Status: Accepted（titleの文字数とMP3末尾の許容量はProvisional）
- Date: 2026-12-22

## 背景

Phase 1 slice 3でMP3 uploadを実装する。ADR 0013でAPI経由のuploadと受け付ける条件は決めたが、次が未確定だった。

- `upload_status`を持つか（DATA_MODEL）
- MP3の判定とduration取得をどう実装するか
- object storageを操作するGoのlibrary
- object storageでのkeyの付け方
- 「初回sign up直後」のonboardingをどう判定するか（DBにflagは持たない）
- Beatのtitleの文字数

## 決定

### 保存の順番と状態

- APIはMP3を検証してobject storageへ保存し、**保存に成功してから**`beats`の行を作る
- `upload_status`列は持たない。`beats`にある行は、常にstorageにMP3がある
- `mime_type`列も持たない。検証を通ったfileは常にMP3なので、storageのobjectに`audio/mpeg`を付けるだけにする
- storageへの保存後にDBへの書き込みが失敗した場合、どこからも参照されないobjectが残る。Phase 5のorphan upload cleanupで扱う（ADR 0013）

### MP3の検証とduration

外部libraryを使わず、MPEG audioのframe headerを自前で解析する。

1. 先頭にID3v2タグがあれば、タグ自身が示す長さだけ読み飛ばす
2. その直後から、MPEG-1 / 2 / 2.5 Layer IIIのframeが始まっていること
3. 各frameのheaderからframeの長さを計算し、次のframeが**隙間なく**続いていることを確かめながら最後までたどる
4. frameの連続が途切れた後に残ってよいのは、末尾タグ（ID3v1、APEv2など）用の最大128KiBまで（Provisional）
5. durationは、全frameのsample数の合計をsample rateで割って求める。CBRとVBRを同じ方法で扱える
6. durationが5秒〜10分の範囲外なら拒否する（ADR 0013）

### object storageの操作

- `github.com/aws/aws-sdk-go-v2`（`service/s3`）を使う。Cloudflare R2の公式例と同じlibraryで、本番とlocalでは接続先の設定だけを変える
- SeaweedFSにはpath style（`http://host/bucket/key`）で接続する
- requestのchecksumは「必要なときだけ」（`WhenRequired`）付ける。SDKの標準（`WhenSupported`）は、S3以外の互換storageで失敗した報告があるため。R2での挙動はADR 0012の方針どおり開発用R2で確認する

### storage key

- `users/{owner_user_id}/beats/{beat_id}.mp3`とする。`beat_id`はAPIがuploadの前に作る
- 利用者のfile名はkeyに使わず、`original_filename`列に保存するだけにする
- user単位でfileをまとめて削除できる。storageはprivateなので、keyにuser IDを含めても外には出ない

### onboarding

- login直後にFirebase Authが返す`isNewUser`（`getAdditionalUserInfo`）が`true`のときだけ、onboarding uploadへ移動する
- Go APIとDBには、onboarding用の値を持たない

### titleとfile名

- titleは前後の空白を除いて1〜200文字（Provisional）。初期値はfile名から拡張子を除いたもの
- `original_filename`は255文字までに切り詰めて保存する

### health check

- ADR 0007のとおり、`/readyz`はstorageを確認しない。storageの障害はuploadのerrorとして返す

## 検討した代替案

- **`upload_status`を持ち、常に`ready`を入れる**: 使わない状態のために、「`pending`の行をどう表示するか」のような判断が増える。直接upload方式に変えるときに列を足せばよい
- **`tcolgate/mp3`を使う**: MIT licenseだが、最後の版は2017年。sync bitが見つかるまで読み飛ばす作りで、frameでないdataをMP3と判定する余地がある
- **完全なMP3 decoder（`go-mp3`系）を使う**: 判定は最も確実。ただし本家は2023年にarchiveされ、forkは個人保守。10分の曲を毎回decodeするCPU負荷もかかる
- **`minio-go`**: 軽いが、R2との組み合わせの公式例がない
- **keyを`beats/{beat_id}.mp3`にする**: 単純だが、user単位の削除にDBからkeyを集める必要がある
- **onboardingを`GET /me`の「今回userを作ったか」で判定する**: login後に最初に呼ばれるAPIが`/me`でないと判定を取りこぼす

## 影響

- `beats`の行があれば必ず再生できる。Room composerの「upload処理中のBeatは選択不可」は、状態そのものがないことで満たされる
- MP3の判定ルールを自分たちで決めてtestできる。仕様は固定されているので、作った後に古くなりにくい
- **弱点**: 自前の解析にbugがあると、正しいMP3を拒否するか、壊れたfileを受け付ける。実在する複数のencoderのMP3をtest dataにして補う
- **弱点**: `isNewUser`は最初のloginの1回だけ`true`になる。その直後にtabを閉じるなどすると、onboardingへは二度と自動で移動しない。Beatが0件のLibraryに大きなupload導線を出すこと（USER_FLOWS）で補う
