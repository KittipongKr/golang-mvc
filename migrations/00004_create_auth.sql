-- +goose Up
CREATE TYPE auth_token_type AS ENUM ('email_verify', 'password_reset');

CREATE TABLE oauth_accounts (
    id               uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at       timestamptz NOT NULL DEFAULT now(),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    deleted_at       timestamptz,

    user_id          uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    provider         varchar(20) NOT NULL CHECK (provider IN ('google', 'line')),
    provider_user_id varchar(255) NOT NULL
);

CREATE UNIQUE INDEX oauth_accounts_provider_key
    ON oauth_accounts (provider, provider_user_id) WHERE deleted_at IS NULL;
CREATE INDEX oauth_accounts_user_id_idx ON oauth_accounts (user_id);

-- token ใช้ครั้งเดียว (ยืนยันอีเมล / รีเซ็ตรหัสผ่าน) เก็บเฉพาะ hash
CREATE TABLE auth_tokens (
    id         uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at timestamptz NOT NULL DEFAULT now(),
    updated_at timestamptz NOT NULL DEFAULT now(),
    deleted_at timestamptz,

    user_id    uuid NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    type       auth_token_type NOT NULL,
    token_hash varchar(255) NOT NULL,
    expires_at timestamptz NOT NULL,
    used_at    timestamptz
);

CREATE UNIQUE INDEX auth_tokens_token_hash_key ON auth_tokens (token_hash);
CREATE INDEX auth_tokens_user_id_type_idx ON auth_tokens (user_id, type);

-- +goose Down
DROP TABLE auth_tokens;
DROP TABLE oauth_accounts;
DROP TYPE auth_token_type;
