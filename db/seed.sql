-- Seed dữ liệu demo cho web bán sách

INSERT INTO books (title, author, price, stock)
VALUES
  ('Lập trình Go từ cơ bản đến nâng cao', 'Nguyễn Văn A', 150000, 20),
  ('Thiết kế hệ thống như một Senior', 'Trần Văn B', 200000, 15),
  ('Clean Code', 'Robert C. Martin', 250000, 10)
ON CONFLICT DO NOTHING;


