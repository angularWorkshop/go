SELECT id,name,capacity,price_cents FROM rooms WHERE capacity>=4 ORDER BY name_key COLLATE "C",id LIMIT 20;
