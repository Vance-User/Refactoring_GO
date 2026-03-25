CREATE TABLE courses (
    id BIGSERIAL PRIMARY KEY,
    code TEXT NOT NULL,
    title TEXT NOT NULL,
    credits INT NOT NULL
);

CREATE INDEX idx_courses_code ON courses(code);