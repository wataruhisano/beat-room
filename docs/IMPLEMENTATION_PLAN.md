# Beatroom Implementation Plan

## 1. 実装原則

- Phaseごとに未確定事項を確認してから実装する
- 各Phaseはdemo可能なvertical sliceで終える
- 後続Phaseのための抽象化を先に作りすぎない
- public Room、tenant isolation、履歴保持を後付けにしない
- 完了条件は「codeがある」ではなく、testと主要UIで挙動を確認できること

## 2. Phase 0 — Decisions and foundation

Status: 完了（2026-11-20）

### 目的

開発・test・deployの最小基盤を作り、未確定な技術判断を記録する。

### 開始時に確認

- Next.js + Go + PostgreSQLを採用するか
- monorepo構成
- auth provider
- object storage
- deployment providerと予算
- package / dependency方針

### Tasks

- repository構成とdevelopment commands
- Web / API / DBのlocal起動
- environment variable管理
- migration framework
- lint / format / typecheck / test
- CI pipeline
- health check
- structured logging / error handlingの基礎
- ADR templateと初期ADR
- skeleton UIとdark theme tokens

### Done

- 新規環境でREADMEだけを使いlocal起動できる
- CIが自動実行される
- empty migrationをCIで適用でき、rollback方針がADRにある
- WebからAPI healthを確認できる

### 結果

- local起動はREADMEとrootの`Makefile`にまとめた
- CIはAPI、migration、Webの3 jobで、pull requestとmainへのpushで実行する
- migrationは`golang-migrate`のbaselineのみ。壊れたmigrationをCIが検知することを確認した
- `/healthz`と`/readyz`の分担は[ADR 0007](adr/0007-health-checks.md)のとおり
- logは`log/slog`のJSON出力で、request IDを付ける。URL pathはtokenを含みうるので、route patternだけを記録する
- dark theme tokensは仮の値。最終的なdesign tokensは未確定（PRD参照）
- local object storageはPhase 1で決める（[ADR 0010](adr/0010-local-object-storage.md)）

## 3. Phase 1 — Account, onboarding, Beat Library, Artists

### 開始時に確認

- 認証UX
- MP3 size / duration上限
- BPM / key / tags候補
- onboardingの終了地点とskip可否
- Artist contact validation
- localのobject storage（[ADR 0010](adr/0010-local-object-storage.md)）

### 確認結果（2026-11-21）

- 認証: Google sign-inのみ。login状態はbrowserで扱い、Goだけが検証する。emailは保存しない（[ADR 0011](adr/0011-login-method-and-auth-state.md)）
- local storage: SeaweedFS。R2の固有挙動は節目で手動確認（[ADR 0012](adr/0012-local-object-storage-seaweedfs.md)）
- upload: API経由。最大20MB、5秒〜10分、bitrate制限なし（[ADR 0013](adr/0013-mp3-upload-via-api.md)）
- BPM / key / tags: 40〜250、24 key、固定tagsで最大5個（[ADR 0014](adr/0014-beat-metadata-candidates.md)）
- onboarding: 初回sign up直後だけ自動遷移、スキップ可、完了後はLibrary。flagはDBに持たない
- contact: 軽い形式check + 正規化、同じArtist内の重複は拒否
- archive: Beat / Artistともarchived filterから復元できる
- 送付済み/未送付filterはPhase 2に回す
- 検索条件: 種類の違う条件はAND、keyの複数選択はOR、tagsの複数選択はAND
- Beat upload: storageへの保存成功後にDBへ登録し、`upload_status`は持たない。MP3は自前のframe解析で検証。storageは`aws-sdk-go-v2`、keyは`users/{owner}/beats/{beat}.mp3`。onboardingはFirebaseの`isNewUser`で判定。tagsとLibraryの絞り込みはslice 4（[ADR 0017](adr/0017-beat-upload-storage-and-mp3-parsing.md)）
- Artist: contactはまとめて置き換え、主要連絡先はちょうど1件、表示名1〜100文字・notes 2,000文字、検索は表示名とcontact、作成順と名前順、paginationなし（上限500件）（[ADR 0016](adr/0016-artist-contacts-and-list.md)）

### 進捗

- slice 1 Login: 完了（Google sign-in、ID token検証、`GET /me`、ADR 0011〜0015）
- slice 2 Artist: 完了（Artist CRUD、複数contact、notes、検索・並び替え、archive / restore、共通header、ADR 0016）
- slice 3 Beat upload: 完了（SeaweedFS、MP3のframe解析、API経由upload、Beat詳細・編集・archive / restore、簡易Library、onboarding、ADR 0017）
- slice 4 Library: 未着手（tags、検索・絞り込み・並び替え）

### Tasks

- authenticationとserver-side user identity
- tenant-scoped data access foundation
- private object storage upload
- MP3 validation / duration extraction
- first Beat onboarding
- Beat CRUD / archive
- Beat Library table
- search / filters / sort
- Artist CRUD / archive
- multiple contacts
- notes
- initial responsive navigation

### Tests

- cross-tenant Beat / Artist access denial
- invalid MP3 / upload failure / retry
- required title
- Artist requires display name + one contact
- archive hides new-selection candidates
- archived Beat / Artistを復元できる

### Done

- 2つのtest account間でdataが混ざらない
- 初回userが1曲uploadしてLibraryで確認できる
- Artistを登録・編集・archiveできる

## 4. Phase 2 — Room creation and public player

### 開始時に確認

- secret token hash方式と長さ
- Roomのdraft / active切替タイミング
- Room openの技術的な判定条件と、誤アクセス時のlock解除手段の要否
- Room名を編集可能にするか
- waveform libraryまたは実装方式

### Tasks

- Room / RoomBeat schema
- Room composer
- 1〜5曲validation
- drag & drop ordering
- message / Download setting
- generated Room name
- secret URL generation
- public Room response boundary
- anonymous session
- first-open transactional lock
- signed audio access / Range support
- mobile-first player
- waveform / seek / next autoplay
- Room detail / copy link
- revoke / archive

### Tests

- 0曲 / 6曲 / duplicate Beat拒否
- 他tenantのArtist / BeatをRoomへ追加不可
- concurrent first openでもlockが一貫する
- locked Roomの変更拒否
- revoke後のRoom / audio access拒否
- mobile browserでplay / seek / autoplay fallback確認

### Done

- Beatmakerが1〜5曲のURLを作り、別browserでログインなし再生できる
- 初回open後にRoomが固定される
- revokeが即時に効く
- Singapore構成（[ADR 0002](adr/0002-deployment-topology.md)）でRoom表示の遅延を実測し、DBのregionやproviderの見直し要否を判断する

## 5. Phase 3 — Reactions, comments, playback analytics

### 開始時に確認

- Like / Want thisのtoggle / 取消 / 重複ルール
- Comment edit / delete authorization
- Comment文字数上限
- progress送信間隔
- anonymous session期間

### Tasks

- interaction event ingestion
- idempotency
- playback summary
- 90% actual-listening completion rule
- Like UI / event
- Want this UI / confirmation message / event
- Beat Comment create / edit / delete
- Download gating / signed URL / event
- privacy-conscious session metadata
- rate limiting

### Tests

- seek-onlyではcompletedにならない
- retryでeventが重複しない
- Commentを別sessionが編集できない
- Download OFFではaccess不可
- Room外のBeatへeventを送れない
- event logにsecret / signed URLを残さない

### Done

- public Roomの全MVP反応が保存される
- analytics summaryがraw eventと整合する
- Artist本人と断定しない表示になっている

## 6. Phase 4 — Dashboard, Artist history, notifications

### 開始時に確認

- activityの保持・pagination
- unread notificationの定義
- 「送信日」をRoom作成日で代用するか、mark-as-sentを追加するか

### Tasks

- Dashboard Recent activity
- recent Rooms
- recently active Artists
- Want this emphasis
- in-app notifications / read state
- Artist detailの最終送信日
- Room単位の折りたたみtimeline
- 各Beatのcompletion / Like / Want this / Comment / Download表示
- 累計送付曲数
- loading / empty / error states

### Tests

- eventから適切なArtist / Roomへnavigationできる
- archived entityを含む過去履歴が表示される
- total play countを主要表示しない
- notification tenant isolation

### Done

- BeatmakerがDashboardから重要反応を見つけ、Artistの過去履歴へ辿れる
- archived dataを壊さずに履歴を表示できる

## 7. Phase 5 — Hardening and release

### Tasks

- full end-to-end suite
- accessibility review
- supported browser matrixでmanual QA
- performance確認（Room load / audio start）
- security review
- storage lifecycle / orphan upload cleanup
- DB backup / restore確認
- backupからの復元によるrollback rehearsal
- validation開始前のcold start解消
- privacy policy / terms / Download説明の準備
- production deployment
- operational dashboard / alerts
- seed / demo data
- READMEとarchitecture docs更新

### Done

- MVP_SCOPEのrelease gateを満たす
- known issuesとout-of-scopeが明記される
- product validationを開始できる

## 8. Post-MVP backlog

優先順位は利用データとinterviewで決める。

- Artist detailのNext Beats recommendation
- Taste Memory
- audio analysisによるBPM / key / tag候補
- 一定期間後の再送候補
- Room expiration / password
- Email / Discord notifications
- BeatStars等の外部購入導線
- sales pipeline
- WAV / stems
- configurable max Beats
- Artist account / stronger identity

## 9. Claude Codeへの進め方

各Phase開始時に、次の順で作業する。

1. 該当Phaseの「開始時に確認」を質問する
2. 既存docsとcodeの差分を確認する
3. そのPhaseのacceptance criteriaをtest caseへ変換する
4. 小さいvertical sliceに分解する
5. schema migration → API → UI → testsの順序をtaskごとに調整する
6. Phase終了時にdocs、README、未確定事項を更新する

一度に全Phaseを実装しない。未確定事項への回答がない場合は、可逆な仮決定をADRに残し、product behaviorを勝手に拡張しない。
