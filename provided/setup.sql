CREATE TABLE rooms (
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
 name text NOT NULL CHECK (char_length(name) BETWEEN 1 AND 80),
 name_key text COLLATE "C" NOT NULL,
 capacity integer NOT NULL CHECK (capacity BETWEEN 1 AND 1000),
 price_cents bigint NOT NULL CHECK (price_cents BETWEEN 0 AND 10000000)
);

INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Cedar','cedar',8,1299),('Elm','elm',4,0),('Small','small',2,500);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z00','z00',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z01','z01',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z02','z02',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z03','z03',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z04','z04',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z05','z05',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z06','z06',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z07','z07',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z08','z08',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z09','z09',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z10','z10',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z11','z11',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z12','z12',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z13','z13',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z14','z14',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z15','z15',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z16','z16',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z17','z17',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z18','z18',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z19','z19',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z20','z20',8,2000);
INSERT INTO rooms(name,name_key,capacity,price_cents) VALUES('Z21','z21',8,2000);
