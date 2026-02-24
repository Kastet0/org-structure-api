-- +goose Up
CREATE TABLE IF NOT EXISTS departments (
  id          SERIAL PRIMARY KEY,
  name        VARCHAR(200) NOT NULL,
  parent_id   INT NULL,
  created_at  TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT fk_departments_parent
    FOREIGN KEY (parent_id)
    REFERENCES departments(id)
    ON DELETE CASCADE
);

-- Уникальность name в пределах одного parent:
-- (NULL в UNIQUE не конфликтует, поэтому делаем частичные индексы)
CREATE UNIQUE INDEX IF NOT EXISTS ux_departments_root_name
  ON departments (name)
  WHERE parent_id IS NULL;

CREATE UNIQUE INDEX IF NOT EXISTS ux_departments_parent_name
  ON departments (parent_id, name)
  WHERE parent_id IS NOT NULL;

CREATE TABLE IF NOT EXISTS employees (
  id            SERIAL PRIMARY KEY,
  department_id INT NOT NULL,
  full_name     VARCHAR(200) NOT NULL,
  position      VARCHAR(200) NOT NULL,
  hired_at      DATE NULL,
  created_at    TIMESTAMPTZ NOT NULL DEFAULT now(),
  CONSTRAINT fk_employees_department
    FOREIGN KEY (department_id)
    REFERENCES departments(id)
    ON DELETE CASCADE
);

CREATE INDEX IF NOT EXISTS ix_departments_parent_id ON departments(parent_id);
CREATE INDEX IF NOT EXISTS ix_employees_department_id ON employees(department_id);

-- +goose Down
DROP TABLE IF EXISTS employees;
DROP INDEX IF EXISTS ix_employees_department_id;
DROP INDEX IF EXISTS ux_departments_parent_name;
DROP INDEX IF EXISTS ux_departments_root_name;
DROP INDEX IF EXISTS ix_departments_parent_id;
DROP TABLE IF EXISTS departments;