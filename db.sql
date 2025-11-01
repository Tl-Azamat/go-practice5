CREATE TABLE jobs (
    id SERIAL PRIMARY KEY,
    title TEXT NOT NULL,
    company TEXT NOT NULL,
    salary INT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

INSERT INTO jobs (title, company, salary)
VALUES
    ('Go Developer', 'Kolesa', 650000),
    ('Backend Developer', 'Google', 1200000),
    ('Frontend Developer', 'Kolesa', 550000),
    ('DevOps Engineer', 'Yandex', 900000);
