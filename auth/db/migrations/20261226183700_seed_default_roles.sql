-- +goose Up
-- +goose StatementBegin
INSERT IGNORE INTO roles (name, description) VALUES
    ('admin', 'Administrator with full access'),
    ('user', 'Regular user with limited access'),
    ('moderator', 'Moderator with elevated privileges');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM roles WHERE name IN ('admin', 'user', 'moderator');
-- +goose StatementEnd
