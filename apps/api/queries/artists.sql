-- artistsとartist_contactsのquery。変更したら `make sqlc` で生成し直す
-- artistsのqueryは、必ず「どれを（id）」と「誰として（owner_user_id）」の両方で絞る（tenant分離、ADR 0005）
-- artist_contactsのqueryは、持ち主を確かめたartistのid（artist_id）だけを受け取る

-- name: CreateArtist :one
INSERT INTO artists (owner_user_id, display_name, notes)
VALUES ($1, $2, $3)
RETURNING *;

-- 自分のArtistを1人取る
-- name: GetArtist :one
SELECT *
FROM artists
WHERE id = $1 AND owner_user_id = $2;

-- 一覧。archivedがtrueならarchive済みだけ、falseなら通常のものだけを返す。
-- patternは検索語をLIKE用に加工したもの（NULLなら検索しない）。
-- 主要連絡先をLEFT JOINで一緒に取る（主要連絡先がなくても行は返る）
-- name: ListArtists :many
SELECT
    a.id,
    a.display_name,
    a.archived_at,
    a.created_at,
    c.type  AS primary_contact_type,
    c.value AS primary_contact_value
FROM artists a
LEFT JOIN artist_contacts c ON c.artist_id = a.id AND c.is_primary
  -- 自分のArtistだけに絞る
WHERE a.owner_user_id = @owner_user_id
  AND (a.archived_at IS NOT NULL) = @archived::bool
  AND (
      sqlc.narg(pattern)::text IS NULL
      OR a.display_name ILIKE sqlc.narg(pattern)
      OR EXISTS (
          SELECT 1 FROM artist_contacts s
          WHERE s.artist_id = a.id AND s.value ILIKE sqlc.narg(pattern)
      )
  )
ORDER BY
    CASE WHEN @sort_by_name::bool THEN lower(a.display_name) END,
    a.created_at DESC
LIMIT 500;

-- 他人のもの・存在しないものなら0件になり、何も返さない（storeでerrNotFoundにする）
-- name: UpdateArtist :one
UPDATE artists
SET display_name = $3, notes = $4, updated_at = now()
WHERE id = $1 AND owner_user_id = $2
RETURNING *;

-- archive済みならarchived_atを変えない（何度呼んでも同じ結果）
-- name: ArchiveArtist :one
UPDATE artists
SET archived_at = COALESCE(archived_at, now()), updated_at = now()
WHERE id = $1 AND owner_user_id = $2
RETURNING *;

-- archived_atをNULLに戻すと、archiveしていない状態になる
-- name: RestoreArtist :one
UPDATE artists
SET archived_at = NULL, updated_at = now()
WHERE id = $1 AND owner_user_id = $2
RETURNING *;

-- 主要連絡先を先頭に、登録順で返す
-- name: ListArtistContacts :many
SELECT *
FROM artist_contacts
WHERE artist_id = $1
ORDER BY is_primary DESC, created_at, id;

-- 連絡先を1件入れる
-- name: CreateArtistContact :exec
INSERT INTO artist_contacts (artist_id, type, value, is_primary)
VALUES ($1, $2, $3, $4);

-- Artist 1人の連絡先を全部消す（編集で入れ直す前に使う）
-- name: DeleteArtistContacts :exec
DELETE FROM artist_contacts
WHERE artist_id = $1;
