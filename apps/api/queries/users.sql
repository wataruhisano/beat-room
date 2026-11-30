-- usersのquery。変更したら `make sqlc` でinternal/db/users.sql.goを生成し直す

-- Firebase UIDからusers.idを取得する。該当がなければpgx.ErrNoRowsを返す
-- name: GetUserIDByAuthSubject :one
SELECT id
FROM users
WHERE auth_subject = $1;

-- usersに1行作り、そのidを返す。
-- 同じuserの別requestが同時に行を作った場合でもUNIQUE違反にせず、既存の行のidを返す。
-- DO NOTHINGはRETURNINGで行を返さないため、値を変えないDO UPDATEを使う
-- name: CreateUser :one
INSERT INTO users (auth_subject, display_name)
VALUES ($1, $2)
ON CONFLICT (auth_subject) DO UPDATE
    SET auth_subject = EXCLUDED.auth_subject
RETURNING id;
