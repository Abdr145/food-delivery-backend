ALTER TABLE users ALTER COLUMN role SET DEFAULT 'client';
UPDATE users SET role = 'client' WHERE role = 'user';
