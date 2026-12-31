-- beatsのquery。変更したら `make sqlc` で生成し直す
-- 必ず「どれを（id）」と「誰として（owner_user_id）」の両方で絞る（tenant分離、ADR 0005）

-- storageへの保存に成功した後に呼ぶ（ADR 0017）
-- name: CreateBeat :one
INSERT INTO beats (
    id, owner_user_id, title, bpm, musical_key,
    duration_ms, storage_key, original_filename, byte_size
)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- 自分のBeatを1曲取る
-- name: GetBeat :one
SELECT *
FROM beats
WHERE id = $1 AND owner_user_id = $2;

-- 一覧。archivedがtrueならarchive済みだけ、falseなら通常のものだけを新しい順に返す。
-- 検索・絞り込み・並び替えはslice 4で足す
-- name: ListBeats :many
SELECT *
FROM beats
WHERE owner_user_id = @owner_user_id
  AND (archived_at IS NOT NULL) = @archived::bool
ORDER BY created_at DESC
LIMIT 500;

-- titleとmetadataを変える。MP3の中身は変えない
-- name: UpdateBeat :one
UPDATE beats
SET title = $3, bpm = $4, musical_key = $5, updated_at = now()
WHERE id = $1 AND owner_user_id = $2
RETURNING *;

-- name: ArchiveBeat :one
UPDATE beats
SET archived_at = COALESCE(archived_at, now()), updated_at = now()
WHERE id = $1 AND owner_user_id = $2
RETURNING *;

-- name: RestoreBeat :one
UPDATE beats
SET archived_at = NULL, updated_at = now()
WHERE id = $1 AND owner_user_id = $2
RETURNING *;
