-- 先让存量账号保留 false，再只为后续注册的账号开启首次引导。
ALTER TABLE users ADD COLUMN IF NOT EXISTS onboarding_pending BOOLEAN NOT NULL DEFAULT FALSE;
ALTER TABLE users ALTER COLUMN onboarding_pending SET DEFAULT TRUE;
