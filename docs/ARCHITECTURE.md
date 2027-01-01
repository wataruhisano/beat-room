# Beatroom Architecture

## 1. Status

技術構成はPhase 0で確定した。判断の理由と捨てた選択肢は[ADR](adr/README.md)に記録する。

| 部品 | 採用 | ADR |
|---|---|---|
| Web | Next.js（表示のみ）/ Vercel | [0001](adr/0001-web-api-monorepo.md)、[0002](adr/0002-deployment-topology.md) |
| API | Go / Cloud Run | [0001](adr/0001-web-api-monorepo.md)、[0002](adr/0002-deployment-topology.md) |
| Database | PostgreSQL / Neon | [0002](adr/0002-deployment-topology.md)、[0006](adr/0006-migration-strategy.md) |
| Object storage | Cloudflare R2（S3互換API） | [0003](adr/0003-object-storage.md) |
| Authentication | Firebase Authentication | [0004](adr/0004-authentication.md) |

## 2. System shape

```text
Beatmaker browser ─┐
                   ├─ Next.js Web ── Go HTTP API ── PostgreSQL
Artist browser ────┘                     │
                                        ├─ Object Storage (private MP3)
                                        └─ Background/async processing (必要になった時のみ)
```

### Web application

- Beatmaker dashboard / CRUD UI
- Public Room player
- mobile-first responsive UI
- audio playback stateとwaveform UI
- serverから許可された短命audio URLを使用

### API

- authenticated Beatmaker operations
- public Room token resolution
- upload orchestration
- event ingestion / idempotency
- tenant authorization
- signed audio access

### PostgreSQL

- users、Beats、Artists、Rooms、RoomBeats
- sessions、interactions、comments、notifications
- migrationによるschema管理

### Object storage

- MP3をprivate bucket/containerに保存
- DBにはprovider URLではなくstorage keyを保存
- uploadはAPI経由（[ADR 0013](adr/0013-mp3-upload-via-api.md)）、再生とdownloadは短命signed URLを利用
- permanent public object URLは使用しない

## 3. Repository layout

monorepoを採用する（[ADR 0001](adr/0001-web-api-monorepo.md)）。

```text
/
├─ apps/
│  ├─ web/                 # Next.js
│  └─ api/                 # Go
├─ db/
│  ├─ migrations/
│  └─ seeds/
├─ docs/
├─ infra/                  # 必要になった時に追加
├─ compose.yaml
└─ README.md
```

toolの選定は[ADR 0005](adr/0005-dependency-policy.md)を参照。

## 4. API boundary

API pathやpayloadの厳密な仕様は実装時に定義する。必要なcapabilityは以下。

### Authenticated capabilities

- current user / onboarding state
- Beat create、upload complete、list/filter/sort、update、archive
- Artist create、list、detail、update、archive、contacts
- Room create、preview、update-before-lock、list、detail、revoke、archive
- Dashboard activity、notifications、mark read
- Room / Artist analytics read

### Public token capabilities

- public Room取得
- audio access取得
- session開始 / 継続
- playback event送信
- Like / Want this操作
- Comment create / edit / delete
- Download accessとevent記録

public endpointはtokenからRoom scopeを決め、clientが送るowner IDや任意のRoom IDを信用しない。

## 5. Critical request flows

### MP3 upload

1. WebがFirebaseのID tokenを付けて、MP3とmetadataをAPIへ送る
2. APIがtokenを検証し、request bodyを20MBまでに制限して読む
3. APIがfile内容からMP3であることを検証し、durationを取得する
4. APIがowner-scopedなstorage key（`users/{owner_user_id}/beats/{beat_id}.mp3`）でobject storageへ保存する
5. 保存に成功してから、APIがBeatの行を作る
6. failure時はclientが入力値を保持したまま再試行できる。参照されないobjectはPhase 5のcleanupで扱う

方式の理由は[ADR 0013](adr/0013-mp3-upload-via-api.md)と[ADR 0017](adr/0017-beat-upload-storage-and-mp3-parsing.md)を参照。

### Public Room load

1. clientがsecret tokenを送る
2. APIがtoken hashでRoomを解決する
3. active / revoked / archivedを判定する
4. 最初の有効openをtransaction内で記録し、`locked_at`を設定する
5. public表示に必要な最小情報だけを返す
6. sessionを発行する

### Playback progress

1. playerが一定間隔または状態変化時に進捗を送る
2. event keyでretryをdeduplicateする
3. serverがpositionの急増を実再生時間として数えない
4. playback summaryを更新する
5. `listened_ms >= duration * 0.9`でcompletedを一度だけ記録する

正確なsampling間隔とbackground tabの扱いはPhase 3で決める。

## 6. Security model

### Tenant isolation

- authenticated routeはserver-side identityからuser IDを得る
- repository/query layerですべてowner scopeを必須にする
- IDだけでresource取得する汎用関数を避ける
- cross-tenant integration testsをCIに入れる
- sqlcのqueryで`owner_user_id`を必須引数にする（[ADR 0005](adr/0005-dependency-policy.md)）。PostgreSQL Row Level Securityは現時点では採用しない

### Secret URLs

- cryptographically secure random tokenを用いる
- token entropyは最低128 bit相当を候補とする
- DBにはtoken hashのみ保存する案を推奨
- application log、analytics、error reportingにfull tokenを残さない
- `Referrer-Policy`等で外部へのtoken漏洩を抑える
- revokeを即時反映する

### Audio

- storageはprivate
- public Room検証後に短命accessを発行
- URL expiryは再生体験を壊さない長さにする
- Range requestsに対応し、seekを可能にする
- Download OFFでもbrowser再生用byte取得自体を完全には防げない。この制限はproduct上明示する

### Input and abuse

- Commentをsanitize / escapeする
- public event、Comment、Download URL発行へrate limitを設ける
- uploadはsizeを読む段階で制限し、拡張子やMIMEではなくMP3のframe構造をserver側で検証する
- CSRF / CORSは認証方式に合わせて設定する

## 7. Consistency and concurrency

- Room初回openとlockはtransactionalに行う
- lock後の編集はserverで必ず拒否する
- Room作成時、1〜5曲・同一owner・重複なしをtransactionで検証する
- Like / Want thisの重複ルールは未確定。決定後DB constraintを置く
- public eventはidempotency keyで二重登録を防ぐ
- archive / revokeとpublic accessのraceをtestする

## 8. Observability

MVPに必要な最低限:

- structured application logs
- request / correlation ID
- error tracking
- upload failure rate
- public Room load / audio error
- DB migration status
- health endpoint

full secret token、Comment本文、contact値、signed URLをlogに含めない。

Phase 0時点の実装:

- APIは`log/slog`のJSONをstdoutへ出力し、requestごとにrequest IDを付けて`X-Request-Id`でも返す
- access logにはURL pathではなくroute pattern（例: `GET /rooms/{token}`）を記録する
- panicはmiddlewareで受け止め、500を返してlogに残す

## 9. Testing strategy

- unit: validation、completion計算、state transition
- integration: DB constraints、tenant isolation、Room lock、revoke、event idempotency
- API contract: authenticated / public response boundaries
- end-to-end: onboarding → Room共有 → Artist反応 →履歴確認
- browser: audio playback、Range / seek、autoplay制限、mobile viewport
- security: token推測困難性、cross-tenant access、revoked access

## 10. Deployment environments

- local: PostgreSQLはDocker Compose、WebとAPIは手元で直接起動（[ADR 0009](adr/0009-development-tooling.md)）。object storageはSeaweedFSをDocker Composeで起動（[ADR 0012](adr/0012-local-object-storage-seaweedfs.md)）。認証はFirebase Auth Emulator（[ADR 0011](adr/0011-login-method-and-auth-state.md)）
- preview/staging: migrationとE2E確認
- production: private storage、TLS、backup、monitoring

providerの構成とcost guardrailは[ADR 0002](adr/0002-deployment-topology.md)を参照。

## 11. Architecture decisions to record

確定した判断は[ADR一覧](adr/README.md)を参照。次の判断は該当Phaseで短いADRとして残す。

- public token storage方式（Phase 2）
- anonymous Room session方式（Phase 2 / Phase 3）
- Comment edit authorization方式（Phase 3）
- playback progress集計方式（Phase 3）
