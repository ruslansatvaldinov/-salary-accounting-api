INSERT INTO departments (name, floor)
VALUES ('Finance', 2), ('HR', 3), ('Engineering', 4)
ON CONFLICT DO NOTHING;
