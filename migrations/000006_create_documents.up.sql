CREATE TABLE IF NOT EXISTS documents (
    id           BIGSERIAL    PRIMARY KEY,
    employee_id  BIGINT       NOT NULL REFERENCES employees(id) ON DELETE CASCADE,
    type         VARCHAR(50)  NOT NULL,
    file_name    VARCHAR(255) NOT NULL,
    storage_path TEXT         NOT NULL,
    uploaded_by  BIGINT       NOT NULL REFERENCES users(id),
    created_at   TIMESTAMPTZ  NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_documents_employee_id ON documents(employee_id);
