UPDATE rooms SET capacity=10 WHERE id=999 RETURNING id,capacity;
