-- Local development test data only. Do NOT run this on a hosted/production database.
INSERT INTO endpoints (id, url, signing_secret)
VALUES ('chaikart-main', 'http://localhost:9000/webhooks', 'dev_secret_123')
ON CONFLICT (id) DO NOTHING;
