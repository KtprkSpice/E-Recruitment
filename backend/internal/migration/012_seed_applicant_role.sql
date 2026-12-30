INSERT INTO roles (name)
SELECT 'applicant'
WHERE NOT EXISTS (
    SELECT 1 FROM roles WHERE name = 'applicant' AND deleted_at IS NULL
);
