CREATE TABLE users(id bigserial PRIMARY KEY,username text NOT NULL,username_key text NOT NULL UNIQUE,password_hash text NOT NULL);
CREATE TABLE sessions(id text PRIMARY KEY,user_id text NOT NULL,digest text NOT NULL UNIQUE,expires timestamptz NOT NULL,active boolean NOT NULL,csrf text NOT NULL DEFAULT '');
CREATE TABLE bookings(id text PRIMARY KEY,user_id text NOT NULL,room text NOT NULL,status text NOT NULL,version integer NOT NULL);
CREATE TABLE families(id text PRIMARY KEY,user_id text NOT NULL,session_id text NOT NULL UNIQUE,active boolean NOT NULL DEFAULT true);
CREATE TABLE refresh(digest text PRIMARY KEY,user_id text NOT NULL,session_id text NOT NULL,family text NOT NULL REFERENCES families(id),parent text NOT NULL,expires timestamptz NOT NULL,active boolean NOT NULL,rotated boolean NOT NULL);
CREATE UNIQUE INDEX one_child_per_parent ON refresh(parent) WHERE parent<>'';
