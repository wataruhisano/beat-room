# ADR 0015: browserからGo APIを直接呼び、CORSで許可したoriginだけを受け付ける

- Status: Accepted
- Date: 2026-11-22

## 背景

ADR 0011で、login状態をbrowserで持ち、ID tokenをheaderに付けてGo APIを呼ぶと決めた。Phase 0のAPI呼び出しはNext.jsのserverからだけだったが、これからはbrowserがAPIを呼ぶ。
Web（local `http://localhost:3000`、本番Vercel）とAPI（local `:8080`、本番Cloud Run）はoriginが違う。browserは、相手が許可しない限り別originへのrequestの結果を読ませない。

## 決定

- browserはGo APIを直接呼ぶ
- GoのCORS middlewareが、環境変数`ALLOWED_ORIGINS`（comma区切り）に列挙したoriginだけを許可する
- 許可するheaderは`Authorization`と`Content-Type`。cookieは使わないので、credentialsは許可しない
- 許可していないoriginからのpreflightには403を返す

## 検討した代替案

- **Next.jsを経由する（rewrite / proxy）**: 同じoriginになりCORSは不要。ただし通信がVercelを経由するため、20MBのMP3 upload（ADR 0013）がVercelのbody sizeや実行時間の制限を受けうる。転送も2段階になる

## 影響

- upload経路が「browser → Go API」の1段で済む
- tokenはcookieではなくAuthorization headerで送るため、cookieを悪用するCSRFは成立しない。CSRF tokenは不要
- **弱点**: 本番のWeb domainを`ALLOWED_ORIGINS`に設定し忘れると、browserからAPIを呼べない。VercelのPreview deploymentはURLが毎回変わるため、previewから本番APIは呼べない。必要になったらpreview用APIか許可方式を見直す
- このsliceで追加したdependency（ADR 0005の運用に従い記録）: `firebase.google.com/go/v4`（ID token検証。認証は自前実装しない、ADR 0004）、`github.com/google/uuid`（sqlcが生成するUUID型。広く使われている）、`firebase`（Web側のGoogle loginとID tokenの取得。Firebase公式のJS SDK）
