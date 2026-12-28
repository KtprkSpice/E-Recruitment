ALTER TABLE departments
ADD CONSTRAINT fk_departments_manager
FOREIGN KEY (manager_id) REFERENCES employees (id)
ON UPDATE CASCADE
ON DELETE SET NULL;