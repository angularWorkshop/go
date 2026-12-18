UPDATE rooms SET capacity=10 WHERE id=1 RETURNING id,capacity;
