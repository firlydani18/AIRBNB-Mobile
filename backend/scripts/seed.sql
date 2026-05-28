INSERT INTO users (full_name, email, password_hash, role)
VALUES
  ('Host Demo', 'host@demo.com', '$2a$10$OquU2h9I8thfNwsRCXxv3uwOQCE/6k35V2oiCe89q9IP0l4PPfA7a', 'host'),
  ('Guest Demo', 'guest@demo.com', '$2a$10$OquU2h9I8thfNwsRCXxv3uwOQCE/6k35V2oiCe89q9IP0l4PPfA7a', 'guest')
ON CONFLICT (email) DO NOTHING;

INSERT INTO roles (name)
VALUES ('guest'), ('host'), ('admin'), ('superadmin')
ON CONFLICT (name) DO NOTHING;

INSERT INTO amenities (name, icon)
VALUES
  ('Wifi', 'wifi'),
  ('AC', 'ac_unit'),
  ('Kitchen', 'kitchen'),
  ('Parking', 'local_parking'),
  ('TV', 'tv'),
  ('Pool', 'pool')
ON CONFLICT (name) DO NOTHING;

INSERT INTO properties (
  host_id, title, description, location, category,
  price_per_night, max_guest, bedroom_count, bathroom_count, house_rules
)
SELECT
  u.id,
  'Modern Villa Ubud',
  'Villa modern dengan pemandangan sawah, cocok untuk remote working dan liburan.',
  'Ubud, Bali',
  'villa',
  950000,
  4,
  2,
  2,
  'No party, no smoking'
FROM users u
WHERE u.email = 'host@demo.com'
AND NOT EXISTS (SELECT 1 FROM properties WHERE title = 'Modern Villa Ubud');

INSERT INTO user_settings (user_id, booking_notif, payment_notif, chat_notif)
SELECT id, TRUE, TRUE, TRUE
FROM users
ON CONFLICT (user_id) DO NOTHING;
