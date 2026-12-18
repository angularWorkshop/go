CREATE TABLE rooms(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,name text NOT NULL,name_key text COLLATE "C" NOT NULL CONSTRAINT rooms_name_key_unique UNIQUE,capacity integer NOT NULL CHECK(capacity BETWEEN 1 AND 1000),price_cents bigint NOT NULL CHECK(price_cents BETWEEN 0 AND 10000000));
CREATE TABLE users(id bigint PRIMARY KEY,display_name text NOT NULL);
CREATE TABLE bookings(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,room_id bigint NOT NULL REFERENCES rooms(id) ON DELETE RESTRICT,user_id bigint NOT NULL REFERENCES users(id) ON DELETE RESTRICT,starts_at timestamptz NOT NULL,ends_at timestamptz NOT NULL,status text NOT NULL CHECK(status IN ('active','cancelled')),CHECK(starts_at<ends_at));
CREATE TABLE audit(id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,booking_id bigint NOT NULL REFERENCES bookings(id),actor_id bigint NOT NULL CHECK(actor_id>0) REFERENCES users(id) DEFERRABLE INITIALLY DEFERRED);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Cedar','cedar',8,1299),('Percent %_','percent %_',4,0);
INSERT INTO users VALUES(1,'Fixture owner');

CREATE EXTENSION IF NOT EXISTS btree_gist;

ALTER TABLE bookings ADD CONSTRAINT bookings_no_active_overlap EXCLUDE USING gist(room_id WITH =,tstzrange(starts_at,ends_at,'[)') WITH &&) WHERE(status='active');
