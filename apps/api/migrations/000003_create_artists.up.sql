-- Artist CRM（PRD 7.5、ADR 0016）
-- artistsはBeatmaker（owner_user_id）ごとに分離する。artist_contactsは親のartistを通して扱う

CREATE TYPE contact_type AS ENUM ('instagram', 'discord', 'email', 'other');

CREATE TABLE artists (
    id            uuid        PRIMARY KEY DEFAULT gen_random_uuid(),
    owner_user_id uuid        NOT NULL REFERENCES users (id),
    display_name  text        NOT NULL,
    notes         text        NOT NULL DEFAULT '',
    archived_at   timestamptz,
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    -- 前後の空白を除いた1〜100文字。APIでも検証するが、DBを最後の防壁にする
    CONSTRAINT artists_display_name_valid
        CHECK (display_name = btrim(display_name) AND char_length(display_name) BETWEEN 1 AND 100),
    CONSTRAINT artists_notes_length CHECK (char_length(notes) <= 2000)
);

-- 一覧（自分のArtistを新しい順）を速く取るため
CREATE INDEX artists_owner_created_idx ON artists (owner_user_id, created_at DESC);

CREATE TABLE artist_contacts (
    id         uuid         PRIMARY KEY DEFAULT gen_random_uuid(),
    artist_id  uuid         NOT NULL REFERENCES artists (id),
    type       contact_type NOT NULL,
    value      text         NOT NULL,
    is_primary boolean      NOT NULL DEFAULT false,
    created_at timestamptz  NOT NULL DEFAULT now(),
    -- 種類ごとの上限はAPIで検証する。DBはemailの最大長（254）を全体の上限にする
    CONSTRAINT artist_contacts_value_length CHECK (char_length(value) BETWEEN 1 AND 254),
    -- 同じArtistに同じ連絡先を2つ登録しない（valueは正規化済み）
    CONSTRAINT artist_contacts_unique_value UNIQUE (artist_id, type, value)
);

-- 主要連絡先はArtistごとに1件まで。「ちょうど1件」はAPIで検証する
CREATE UNIQUE INDEX artist_contacts_one_primary ON artist_contacts (artist_id) WHERE is_primary;
