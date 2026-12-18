CREATE EXTENSION IF NOT EXISTS btree_gist;
CREATE TABLE IF NOT EXISTS users (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 username text NOT NULL, username_key text NOT NULL UNIQUE,
 password_hash text NOT NULL, role text NOT NULL DEFAULT 'user' CHECK(role IN ('user','admin'))
);
-- Pre-auth course users retain their IDs and display_name; locked credentials
-- require explicit provisioning, never a shared password or invented admin.
ALTER TABLE users ADD COLUMN IF NOT EXISTS username text;
ALTER TABLE users ADD COLUMN IF NOT EXISTS username_key text;
ALTER TABLE users ADD COLUMN IF NOT EXISTS password_hash text;
ALTER TABLE users ADD COLUMN IF NOT EXISTS role text DEFAULT 'user';
ALTER TABLE users ADD COLUMN IF NOT EXISTS display_name text NOT NULL DEFAULT '';
ALTER TABLE users ALTER COLUMN display_name SET DEFAULT '';
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM information_schema.columns WHERE table_schema=current_schema() AND table_name='users' AND column_name='id' AND is_identity='NO' AND column_default IS NULL) THEN
  CREATE SEQUENCE IF NOT EXISTS legacy_users_id_seq OWNED BY users.id;
  PERFORM setval('legacy_users_id_seq', COALESCE((SELECT max(id) FROM users),0)+1, false);
  ALTER TABLE users ALTER COLUMN id SET DEFAULT nextval('legacy_users_id_seq');
 END IF;
END $$;
UPDATE users SET username='legacy_' || id WHERE username IS NULL;
UPDATE users SET username_key='legacy_' || id WHERE username_key IS NULL;
UPDATE users SET password_hash='!' WHERE password_hash IS NULL;
UPDATE users SET role='user' WHERE role IS NULL;
ALTER TABLE users ALTER COLUMN username SET NOT NULL;
ALTER TABLE users ALTER COLUMN username_key SET NOT NULL;
ALTER TABLE users ALTER COLUMN password_hash SET NOT NULL;
ALTER TABLE users ALTER COLUMN role SET NOT NULL;
CREATE UNIQUE INDEX IF NOT EXISTS users_username_key_unique ON users(username_key);
CREATE TABLE IF NOT EXISTS rooms (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 name text NOT NULL CHECK(char_length(name) BETWEEN 1 AND 80),
 name_key text COLLATE "C" NOT NULL UNIQUE,
 capacity integer NOT NULL CHECK(capacity BETWEEN 1 AND 1000),
 price_cents bigint NOT NULL CHECK(price_cents BETWEEN 0 AND 10000000)
);
CREATE TABLE IF NOT EXISTS bookings (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 room_id bigint NOT NULL REFERENCES rooms(id) ON DELETE RESTRICT,
 user_id bigint NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 starts_at timestamptz NOT NULL, ends_at timestamptz NOT NULL,
 status text NOT NULL DEFAULT 'active' CHECK(status IN ('active','cancelled')),
 CHECK(starts_at < ends_at),
 EXCLUDE USING gist(room_id WITH =, tstzrange(starts_at,ends_at,'[)') WITH &&) WHERE(status='active')
);
CREATE TABLE IF NOT EXISTS families (
 sid text PRIMARY KEY, user_id bigint NOT NULL REFERENCES users(id),
 expires_at timestamptz NOT NULL, revoked boolean NOT NULL DEFAULT false
);
CREATE TABLE IF NOT EXISTS refresh_tokens (
 digest text PRIMARY KEY, sid text NOT NULL REFERENCES families(sid), consumed boolean NOT NULL DEFAULT false
);
CREATE TABLE IF NOT EXISTS schema_versions(version integer PRIMARY KEY);
INSERT INTO schema_versions VALUES(1) ON CONFLICT DO NOTHING;
