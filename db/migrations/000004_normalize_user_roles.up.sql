CREATE OR REPLACE FUNCTION normalize_user_role()
RETURNS trigger AS $$
BEGIN
    IF NEW.role IS NULL OR NEW.role = 'user' THEN
        NEW.role := 'client';
    END IF;
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

DROP TRIGGER IF EXISTS trg_normalize_user_role ON users;
CREATE TRIGGER trg_normalize_user_role
BEFORE INSERT OR UPDATE ON users
FOR EACH ROW
EXECUTE FUNCTION normalize_user_role();
