-- +goose Up
ALTER TABLE shipping_documents
    DROP CONSTRAINT shipping_documents_file_size_check,
    ADD CONSTRAINT shipping_documents_file_size_check
        CHECK (file_size > 0 AND file_size <= 52428800);

-- +goose Down
-- Restore the limit for new writes while retaining documents uploaded at 50 MB.
ALTER TABLE shipping_documents
    DROP CONSTRAINT shipping_documents_file_size_check,
    ADD CONSTRAINT shipping_documents_file_size_check
        CHECK (file_size > 0 AND file_size <= 20971520) NOT VALID;
