-- +goose Up

CREATE TABLE courses (
    id         BIGSERIAL    PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    title      VARCHAR(255) NOT NULL
);

CREATE INDEX idx_courses_deleted_at ON courses (deleted_at);

CREATE TABLE chapters (
    id         BIGSERIAL    PRIMARY KEY,
    created_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ,
    deleted_at TIMESTAMPTZ,
    course_id  BIGINT       NOT NULL REFERENCES courses (id) ON DELETE CASCADE,
    title      VARCHAR(255) NOT NULL,
    content    TEXT         NOT NULL DEFAULT ''
);

CREATE INDEX idx_chapters_deleted_at ON chapters (deleted_at);
CREATE INDEX idx_chapters_course_id  ON chapters (course_id);

-- +goose Down

DROP TABLE IF EXISTS chapters;
DROP TABLE IF EXISTS courses;
