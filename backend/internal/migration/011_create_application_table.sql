CREATE TABLE applications (
    id BIGINT UNSIGNED NOT NULL AUTO_INCREMENT,
    candidate_id BIGINT UNSIGNED NOT NULL,
    job_listing_id BIGINT UNSIGNED NOT NULL,
    stage VARCHAR(50) NOT NULL DEFAULT 'hr_review',
    cv TEXT NOT NULL,
    expected_salary DECIMAL(15, 2) NULL DEFAULT NULL,
    available_start_date DATE NULL DEFAULT NULL,
    source VARCHAR(100) NOT NULL,
    hr_user_id BIGINT UNSIGNED NULL,
    hr_tag VARCHAR(100) NULL,
    hr_notes TEXT NULL,
    hr_reviewed_at TIMESTAMP NULL DEFAULT NULL,
    manager_user_id BIGINT UNSIGNED NULL,
    manager_tag VARCHAR(100) NULL,
    manager_notes TEXT NULL,
    manager_reviewed_at TIMESTAMP NULL DEFAULT NULL,
    applied_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    hired_at TIMESTAMP NULL DEFAULT NULL,
    rejected_at TIMESTAMP NULL DEFAULT NULL,
    rejected_reason TEXT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    deleted_at TIMESTAMP NULL DEFAULT NULL,
    PRIMARY KEY (id),
    KEY idx_applications_candidate_id (candidate_id),
    KEY idx_applications_job_listing_id (job_listing_id),
    KEY idx_applications_stage_applied_at (stage, applied_at),
    KEY idx_applications_hr_user_id (hr_user_id),
    KEY idx_applications_manager_user_id (manager_user_id),
    CONSTRAINT fk_applications_candidate
        FOREIGN KEY (candidate_id) REFERENCES candidates (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT,
    CONSTRAINT fk_applications_job_listing
        FOREIGN KEY (job_listing_id) REFERENCES job_listings (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT,
    CONSTRAINT fk_applications_hr_user
        FOREIGN KEY (hr_user_id) REFERENCES users (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT,
    CONSTRAINT fk_applications_manager_user
        FOREIGN KEY (manager_user_id) REFERENCES users (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT
);