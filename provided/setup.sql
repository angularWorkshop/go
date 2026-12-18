CREATE TABLE rooms (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
 name_key text COLLATE "C" NOT NULL,
 capacity integer NOT NULL CHECK (capacity BETWEEN 1 AND 1000),
 price_cents bigint NOT NULL CHECK (price_cents BETWEEN 0 AND 10000000)
);
CREATE TABLE users(id bigint PRIMARY KEY,display_name text NOT NULL);
CREATE TABLE bookings(
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 room_id bigint NOT NULL REFERENCES rooms(id) ON DELETE RESTRICT,
 user_id bigint NOT NULL REFERENCES users(id) ON DELETE RESTRICT,
 starts_at timestamptz NOT NULL,ends_at timestamptz NOT NULL,
 status text NOT NULL CHECK(status IN ('active','cancelled'))
);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Cedar','cedar',8,1299),('Elm','elm',4,1),('Empty','empty',12,2500);INSERT INTO users VALUES(1,'Owner'),(2,'Other');
INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES(1,1,'2026-11-30T23:59:59Z','2026-11-30T23:59:59Z'::timestamptz+interval '1 hour','active');
INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES(1,1,'2026-12-01T00:00:00Z','2026-12-01T00:00:00Z'::timestamptz+interval '1 hour','active');
INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES(2,1,'2026-12-01T00:00:00Z','2026-12-01T00:00:00Z'::timestamptz+interval '1 hour','active');
INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES(1,1,'2026-12-31T23:59:59Z','2026-12-31T23:59:59Z'::timestamptz+interval '1 hour','active');
INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES(2,1,'2027-01-01T00:00:00Z','2027-01-01T00:00:00Z'::timestamptz+interval '1 hour','active');
INSERT INTO bookings(room_id,user_id,starts_at,ends_at,status) VALUES(2,1,'2027-01-02T00:00:00Z','2027-01-02T00:00:00Z'::timestamptz+interval '1 hour','active');
