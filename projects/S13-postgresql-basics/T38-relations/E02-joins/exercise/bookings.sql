SELECT b.id AS booking_id,r.name AS room_name,b.starts_at,b.status FROM bookings AS b INNER JOIN rooms AS r ON TRUE ORDER BY b.id;
