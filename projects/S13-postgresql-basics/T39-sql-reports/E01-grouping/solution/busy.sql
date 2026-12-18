SELECT r.id AS room_id,count(b.id) AS active_count FROM rooms AS r LEFT JOIN bookings AS b ON b.room_id=r.id AND b.status='active' GROUP BY r.id HAVING count(b.id)>=2 ORDER BY r.id;
