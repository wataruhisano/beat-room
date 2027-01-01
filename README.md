# Beatroom

BeatmakerがArtistごとにprivateなBeat pack（Room）を作り、secret URLで共有して、反応をArtist単位で蓄積するWebアプリです。現在はMVPを開発中です。

Artistは登録不要でRoomを開いて試聴と反応ができ、Beatmakerは「誰に、いつ、何を送り、どう反応されたか」を後から確認できます。

## 構成

| 領域 | 技術 |
|---|---|
| Web | Next.js（App Router）、TypeScript、Tailwind CSS |
| API | Go（`net/http`）、`log/slog`、sqlc + pgx |
| DB | PostgreSQL、golang-migrate |
| 認証 | Firebase Authentication（Google sign-in）。localはAuth Emulator |
| 本番（予定） | Vercel、Cloud Run、Neon、Cloudflare R2 |
| CI | GitHub Actions、Dependabot |

Webは表示を担当し、業務logicと認可はGo APIに置きます。判断の理由は[ADR一覧](docs/adr/README.md)にあります。

```text
apps/
  api/   Go API
  web/   Next.js
docs/    要件、設計、ADR
```

## Local開発

### 必要なもの

| Tool | Version |
|---|---|
| Go | 1.27以上 |
| Node.js | 26（`.nvmrc`） |
| pnpm | 12 |
| Docker Engine + Compose | Compose v2以上 |
| GNU Make | 4以上 |
| golangci-lint | v2.15.0（`make check`で使用） |

### 初回setup

```bash
make setup
```

`.env`と`apps/web/.env.local`をexampleからcopyし、Webの依存をinstallします。既存の`.env`は上書きしません。

以前にsetupした環境では、`.env.example`と`apps/web/.env.example`に追加された変数（Firebase、`ALLOWED_ORIGINS`、`NEXT_PUBLIC_*`、`S3_*`、`TEST_S3_*`）を、手元の`.env`と`apps/web/.env.local`へ追記してください。

### 起動

```bash
make db-up
make migrate
make api
```

別のterminalで次を実行します。

```bash
make web
```

http://localhost:3000 を開くとlogin画面に移動し、`API: ok`と表示されれば起動できています。

- 必ず`localhost`で開きます。`127.0.0.1`で開くと、APIの`ALLOWED_ORIGINS`と一致せずCORSで拒否されます
- 「Googleでlogin」を押すと、本物のGoogleではなくAuth Emulatorのlogin画面が開きます。「Add new account」→「Auto-generate user information」でtest userを作れます
- login後、homeに自分の`users.id`が表示されれば、Web → API → DBがつながっています
- 上部の「Artists」から、Artistの追加・編集・検索・archiveができます
- 上部の「Library」から、MP3（20MBまで、5秒〜10分）のupload、Beatの編集・archiveができます。初めてloginしたtest userは、最初のBeatの登録画面（onboarding）に移動します

| URL | 内容 |
|---|---|
| http://localhost:3000 | Web |
| http://localhost:4000/auth | Auth Emulatorの管理画面（作ったtest userの一覧） |
| http://localhost:8080/healthz | APIのprocess確認 |
| http://localhost:8080/readyz | APIからDBへの接続確認 |
| http://localhost:8333 | SeaweedFS（MP3を入れるobject storage、S3 API）。browserで開く場所ではない |

### Command

| Command | 内容 |
|---|---|
| `make help` | command一覧 |
| `make check` | API、Webのformat、lint、型チェック、sqlcの生成codeの確認、test。先に`make db-up`が必要 |
| `make test-db` | test用DB（`beatroom_test`）を作り、migrationを適用する。`make check`が自動で実行する |
| `make sqlc` | `apps/api/queries`のSQLからGoのcodeを生成する |
| `make db-down` | PostgreSQL、Auth Emulator、SeaweedFSを停止する。DBとstorageのdataは残る |

Auth Emulatorのtest userは、Emulatorを止めると消えます。DBの`users`には行が残るので、同じ人として再loginはできません（新しいtest userとして登録されます）。

APIのtestの一部は、本物のPostgreSQLとSeaweedFSを使います。接続先は`.env`の`TEST_DATABASE_URL`と`TEST_S3_*`で、開発用とは別のDB（`beatroom_test`）とbucket（`beatroom-test`）です。testが開発用のdataを消すことはありません。これらの変数がないと該当するtestはskipされるので、以前にsetupした環境では`.env.example`から追記してください。

PostgreSQLのdataを消して作り直す場合は、`docker compose down -v`の後に`make db-up`と`make migrate`を実行します。

## Docs

- [PRD](docs/PRD.md)：要件と未確定事項
- [MVP scope](docs/MVP_SCOPE.md)：scopeとrelease条件
- [User flows](docs/USER_FLOWS.md)：画面とflow
- [Architecture](docs/ARCHITECTURE.md)
- [Data model](docs/DATA_MODEL.md)
- [Implementation plan](docs/IMPLEMENTATION_PLAN.md)：Phase計画と進捗
- [ADR](docs/adr/README.md)：技術判断の記録
