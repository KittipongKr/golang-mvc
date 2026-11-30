-- +goose Up
CREATE TABLE grade_levels (
    id         int GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name       varchar(60) NOT NULL,  -- ประถม / ม.ต้น / ม.ปลาย / มหาวิทยาลัย
    sort_order int NOT NULL DEFAULT 0
);

-- +goose Down
DROP TABLE grade_levels;
