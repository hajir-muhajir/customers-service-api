INSERT INTO nationalities (name, code)
VALUES
  ('Indonesia', 'ID'),
  ('Malaysia', 'MY'),
  ('Singapore', 'SG'),
  ('United States', 'US'),
  ('Japan', 'JP')
ON CONFLICT (code) DO NOTHING;