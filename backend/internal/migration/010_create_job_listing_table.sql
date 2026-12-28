CREATE TABLE job_listings (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    title VARCHAR(100) NOT NULL,
    slug VARCHAR(150) NOT NULL,
    description TEXT NULL,
    department_id BIGINT UNSIGNED NOT NULL,
    position_id BIGINT UNSIGNED NOT NULL,
    requested_by_user_id BIGINT UNSIGNED NOT NULL,
    contract_type VARCHAR(50) NOT NULL,
    work_system VARCHAR(50) NOT NULL,
    location VARCHAR(100) NULL,
    quota INT UNSIGNED NOT NULL DEFAULT 1,
    requirements TEXT NOT NULL,
    responsibility TEXT NOT NULL,
    salary_min DECIMAL(15, 2) NULL DEFAULT NULL,
    salary_max DECIMAL(15, 2) NULL DEFAULT NULL,
    is_salary_visible BOOLEAN NOT NULL DEFAULT FALSE,
    approval_status VARCHAR(50) NOT NULL DEFAULT 'pending_hr',
    hr_reviewed_by_user_id BIGINT UNSIGNED NULL,
    hr_reviewed_at TIMESTAMP NULL DEFAULT NULL,
    hr_notes TEXT NULL,
    owner_reviewed_by_user_id BIGINT UNSIGNED NULL,
    owner_reviewed_at TIMESTAMP NULL DEFAULT NULL,
    owner_notes TEXT NULL,
    published_at TIMESTAMP NULL DEFAULT NULL,
    deadline DATE NULL,
    is_active BOOLEAN NOT NULL DEFAULT FALSE,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    PRIMARY KEY (id),
    UNIQUE KEY uq_job_listings_slug (slug),
    KEY idx_job_listings_department_id (department_id),
    KEY idx_job_listings_position_id (position_id),
    KEY idx_job_listings_requested_by_user_id (requested_by_user_id),
    KEY idx_job_listings_hr_reviewed_by_user_id (hr_reviewed_by_user_id),
    KEY idx_job_listings_owner_reviewed_by_user_id (owner_reviewed_by_user_id),
    KEY idx_job_listings_status_created_at (approval_status, created_at),
    CONSTRAINT fk_job_listings_department
        FOREIGN KEY (department_id) REFERENCES departments (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT,
    CONSTRAINT fk_job_listings_position
        FOREIGN KEY (position_id) REFERENCES positions (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT,
    CONSTRAINT fk_job_listings_requester
        FOREIGN KEY (requested_by_user_id) REFERENCES users (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT,
    CONSTRAINT fk_job_listings_hr_reviewer
        FOREIGN KEY (hr_reviewed_by_user_id) REFERENCES users (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT,
    CONSTRAINT fk_job_listings_owner_reviewer
        FOREIGN KEY (owner_reviewed_by_user_id) REFERENCES users (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT
);