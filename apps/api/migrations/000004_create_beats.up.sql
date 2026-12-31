-- Beat（PRD 7.2、ADR 0013、0014、0017）
-- beatsはBeatmaker（owner_user_id）ごとに分離する。MP3の中身はobject storageに置き、ここにはkeyだけを持つ。
-- storageへの保存に成功してから行を作るので、行があれば必ずMP3がある（upload_statusは持たない）

CREATE TABLE beats (
    -- APIがuploadの前に作る（storage_keyに使うため）。DBのdefaultは使わない
    id                uuid        PRIMARY KEY,
    owner_user_id     uuid        NOT NULL REFERENCES users (id),
    title             text        NOT NULL,
    bpm               smallint,
    musical_key       text,
    duration_ms       integer     NOT NULL,
    storage_key       text        NOT NULL,
    original_filename text        NOT NULL,
    byte_size         bigint      NOT NULL,
    archived_at       timestamptz,
    created_at        timestamptz NOT NULL DEFAULT now(),
    updated_at        timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT beats_title_valid
        CHECK (title = btrim(title) AND char_length(title) BETWEEN 1 AND 200),
    CONSTRAINT beats_bpm_range CHECK (bpm BETWEEN 40 AND 250),
    -- 24 keyのcanonical表記だけ（ADR 0014）
    CONSTRAINT beats_musical_key_valid CHECK (musical_key IN (
        'C', 'C#', 'D', 'D#', 'E', 'F', 'F#', 'G', 'G#', 'A', 'A#', 'B',
        'Cm', 'C#m', 'Dm', 'D#m', 'Em', 'Fm', 'F#m', 'Gm', 'G#m', 'Am', 'A#m', 'Bm'
    )),
    -- 長さとsizeの上限はconfigで変えられるようにAPIで検証する（ADR 0013）。DBは正の値だけを守る
    CONSTRAINT beats_duration_positive CHECK (duration_ms > 0),
    CONSTRAINT beats_byte_size_positive CHECK (byte_size > 0),
    CONSTRAINT beats_original_filename_length CHECK (char_length(original_filename) BETWEEN 1 AND 255),
    CONSTRAINT beats_storage_key_unique UNIQUE (storage_key)
);

-- 一覧（自分のBeatを新しい順）を速く取るため
CREATE INDEX beats_owner_created_idx ON beats (owner_user_id, created_at DESC);
