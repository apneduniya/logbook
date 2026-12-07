-- +goose Up
ALTER TABLE oauth_apps DROP CONSTRAINT oauth_apps_verification_status_check;
ALTER TABLE oauth_apps ADD CONSTRAINT oauth_apps_verification_status_check
    CHECK (verification_status IN ('unverified', 'pending', 'verified', 'rejected'));

-- +goose Down
UPDATE oauth_apps SET verification_status = 'unverified' WHERE verification_status = 'pending';
ALTER TABLE oauth_apps DROP CONSTRAINT oauth_apps_verification_status_check;
ALTER TABLE oauth_apps ADD CONSTRAINT oauth_apps_verification_status_check
    CHECK (verification_status IN ('unverified', 'verified', 'rejected'));
