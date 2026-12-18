CREATE TABLE rooms (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
 name_key text COLLATE "C" NOT NULL,
 capacity integer NOT NULL CHECK (capacity BETWEEN 1 AND 1000),
 price_cents bigint NOT NULL CHECK (price_cents BETWEEN 0 AND 10000000)
);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Cedar','cedar',8,1299),('Elm','elm',4,0),('Birch','birch',6,2000);
