-- +goose Up
CREATE TYPE user_role AS ENUM ('student', 'tutor', 'admin', 'finance', 'support');
CREATE TYPE user_status AS ENUM ('active', 'suspended', 'deleted');

CREATE TABLE users (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    deleted_at       timestamptz,  -- soft delete

    email            varchar(255) NOT NULL,
    password_hash    varchar(255), -- argon2 / null ถ้าใช้ social login อย่างเดียว
    role             user_role NOT NULL DEFAULT 'student',
    full_name        varchar(150) NOT NULL,
    avatar_url       text,
    grade_level_id   int REFERENCES grade_levels (id),
    birth_date       date,         -- ใช้ตรวจอายุ < 18 (PDPA)
    status           user_status NOT NULL DEFAULT 'active',
    email_verified_at timestamptz,
    last_login_at    timestamptz
);

-- unique เฉพาะแถวที่ยังไม่ถูก soft delete: อีเมลของบัญชีที่ลบแล้วสมัครใหม่ได้
CREATE UNIQUE INDEX users_email_key ON users (lower(email)) WHERE deleted_at IS NULL;
CREATE INDEX users_role_idx ON users (role);
CREATE INDEX users_status_idx ON users (status);
CREATE INDEX users_grade_level_id_idx ON users (grade_level_id);

-- +goose Down
DROP TABLE users;
DROP TYPE user_status;
DROP TYPE user_role;
