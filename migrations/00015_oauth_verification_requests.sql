-- +goose Up
ALTER TABLE oauth_apps DROP CONSTRAINT oauth_apps_verification_status_check;
ALTER TABLE oauth_apps ADD CONSTRAINT oauth_apps_verification_status_check
    CHECK (verification_status IN ('unverified', 'pending', 'verified', 'rejected'));

-- When a maker admin last rejected the app or revoked its verification;
-- null once a maker admin verifies it. Until then the app gets no user
-- tokens, however its owner edits it or asks for verification again.
ALTER TABLE oauth_apps ADD COLUMN rejected_at timestamptz;
UPDATE oauth_apps SET rejected_at = updated_at WHERE verification_status = 'rejected';

-- +goose Down
ALTER TABLE oauth_apps DROP COLUMN rejected_at;
UPDATE oauth_apps SET verification_status = 'unverified' WHERE verification_status = 'pending';
ALTER TABLE oauth_apps DROP CONSTRAINT oauth_apps_verification_status_check;
ALTER TABLE oauth_apps ADD CONSTRAINT oauth_apps_verification_status_check
    CHECK (verification_status IN ('unverified', 'verified', 'rejected'));
