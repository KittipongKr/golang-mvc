-- +goose Up
CREATE TYPE approval_status AS ENUM ('pending', 'approved', 'rejected');

-- 1 ต่อ 1 กับ users (role = tutor)
CREATE TABLE tutor_profiles (
    user_id              uuid PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    created_at           timestamptz NOT NULL DEFAULT now(),
    updated_at           timestamptz NOT NULL DEFAULT now(),
    deleted_at           timestamptz,

    headline             varchar(200),
    bio                  text,
    education            text,         -- วุฒิการศึกษา
    verification_doc_url text,
    approval_status      approval_status NOT NULL DEFAULT 'pending', -- TU-AUTH-04
    approved_by          uuid REFERENCES users (id),
    approved_at          timestamptz,
    rejected_reason      text
);

CREATE INDEX tutor_profiles_approval_status_idx ON tutor_profiles (approval_status);

-- นักเรียนติดตามติวเตอร์ (เลิกติดตาม = ตั้ง deleted_at, ติดตามอีกครั้ง = ตั้งกลับเป็น NULL)
CREATE TABLE follows (
    student_id uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    tutor_id   uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,

    PRIMARY KEY (student_id, tutor_id),
    CHECK (student_id <> tutor_id)
);

CREATE INDEX follows_tutor_id_idx ON follows (tutor_id);

-- +goose Down
DROP TABLE follows;
DROP TABLE tutor_profiles;
DROP TYPE approval_status;
