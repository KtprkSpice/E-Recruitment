ALTER TABLE employees
    ADD CONSTRAINT fk_employees_position
        FOREIGN KEY (position_id) REFERENCES positions (id)
        ON UPDATE CASCADE
        ON DELETE RESTRICT,
    ADD KEY idx_employees_position_id (position_id);