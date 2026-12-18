ALTER TABLE rooms ADD CONSTRAINT rooms_name_key_unique UNIQUE(name_key);
ALTER TABLE rooms ADD CONSTRAINT rooms_price_cents_check CHECK(price_cents BETWEEN 0 AND 10000000);
ALTER TABLE bookings ADD CONSTRAINT bookings_period_check CHECK(starts_at<ends_at);
