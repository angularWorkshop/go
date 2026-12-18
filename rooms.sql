SELECT r.id AS room_id,r.name AS room_name,b.id AS booking_id FROM rooms AS r INNER JOIN bookings AS b ON b.room_id=r.id ORDER BY r.id,b.id;
