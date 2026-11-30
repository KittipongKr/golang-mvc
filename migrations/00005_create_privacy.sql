-- +goose Up
CREATE TYPE consent_type AS ENUM ('terms', 'privacy', 'guardian');
CREATE TYPE deletion_status AS ENUM ('requested', 'processing', 'done', 'rejected');

-- บันทึกการยินยอม (PDPA)
CREATE TABLE consents (
    id            uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at    timestamptz NOT NULL DEFAULT now(),
    updated_at    timestamptz NOT NULL DEFAULT now(),
    deleted_at    timestamptz,

    user_id       uuid NOT NULL REFERENCES users (id),
    type          consent_type NOT NULL,
    version       varchar(20) NOT NULL,
    accepted_at   timestamptz NOT NULL DEFAULT now(),
    guardian_name varchar(150)  -- กรณีอายุ < 18 ปี
);

CREATE INDEX consents_user_id_type_idx ON consents (user_id, type);

-- คำขอลบข้อมูลส่วนบุคคล (PDPA)
CREATE TABLE data_deletion_requests (
    id           uuid PRIMARY KEY DEFAULT gen_random_uuid(),
    created_at   timestamptz NOT NULL DEFAULT now(),
    updated_at   timestamptz NOT NULL DEFAULT now(),
    deleted_at   timestamptz,

    user_id      uuid NOT NULL REFERENCES users (id),
    status       deletion_status NOT NULL DEFAULT 'requested',
    requested_at timestamptz NOT NULL DEFAULT now(),
    due_at       timestamptz NOT NULL, -- ครบกำหนดตอบตาม PDPA
    handled_by   uuid REFERENCES users (id),
    handled_at   timestamptz
);

CREATE INDEX data_deletion_requests_user_id_idx ON data_deletion_requests (user_id);
CREATE INDEX data_deletion_requests_status_due_idx ON data_deletion_requests (status, due_at);

-- +goose Down
DROP TABLE data_deletion_requests;
DROP TABLE consents;
DROP TYPE deletion_status;
DROP TYPE consent_type;
