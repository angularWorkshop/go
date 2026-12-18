SELECT id,room_id,starts_at FROM bookings WHERE starts_at>=TIMESTAMPTZ '2026-12-01T00:00:00Z' AND starts_at<=TIMESTAMPTZ '2027-01-01T00:00:00Z' ORDER BY starts_at,id LIMIT 2 OFFSET 1;
