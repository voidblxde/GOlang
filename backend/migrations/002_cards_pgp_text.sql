DO $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_name = 'cards' AND column_name = 'encrypted_number' AND udt_name = 'bytea'
    ) THEN
        ALTER TABLE cards
            ALTER COLUMN encrypted_number TYPE TEXT USING convert_from(encrypted_number, 'UTF8'),
            ALTER COLUMN encrypted_expiry TYPE TEXT USING convert_from(encrypted_expiry, 'UTF8');
    END IF;
END $$;
