-- Only the first administrator completes setup. Never reopen an existing seal.
DROP TRIGGER first_user ON users;
CREATE TRIGGER first_admin AFTER INSERT OR UPDATE OF role ON users
 FOR EACH ROW WHEN (NEW.role = 'Admin') EXECUTE FUNCTION seal_first_run();
UPDATE settings SET setup_closed=true WHERE NOT setup_closed
 AND EXISTS (SELECT FROM users WHERE role='Admin');
