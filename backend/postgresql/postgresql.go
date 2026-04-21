package postgresql

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
}

func NewPool(databaseURL string) (*DB, error) {
	config, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("error parsing generic pool config: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), config)
	if err != nil {
		return nil, fmt.Errorf("error connecting to database: %w", err)
	}

	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("error pinging database: %w", err)
	}

	db := &DB{Pool: pool}

	// For simplicity, we initialize schema here during development
	if err := db.InitSchema(); err != nil {
		return nil, fmt.Errorf("error initializing schema: %w", err)
	}

	return db, nil
}

func (db *DB) Close() {
	db.Pool.Close()
}

func (db *DB) InitSchema() error {
	schema := `
	CREATE EXTENSION IF NOT EXISTS "uuid-ossp";

	DO $$ BEGIN
		CREATE TYPE user_role AS ENUM ('admin', 'farmer', 'buyer');
	EXCEPTION
		WHEN duplicate_object THEN null;
	END $$;

	DO $$ BEGIN
		CREATE TYPE buyer_type AS ENUM ('individual', 'shops', 'restaurants', 'other');
	EXCEPTION
		WHEN duplicate_object THEN null;
	END $$;

	DO $$ BEGIN
		CREATE TYPE language_enum AS ENUM ('english', 'hindi', 'punjabi');
	EXCEPTION
		WHEN duplicate_object THEN null;
	END $$;

	DO $$ BEGIN
		CREATE TYPE listing_status AS ENUM ('pending', 'approved', 'removed');
	EXCEPTION
		WHEN duplicate_object THEN null;
	END $$;

	DO $$ BEGIN
		CREATE TYPE order_status AS ENUM ('pending', 'confirmed', 'completed', 'cancelled');
	EXCEPTION
		WHEN duplicate_object THEN null;
	END $$;

	DO $$ BEGIN
		CREATE TYPE payment_status AS ENUM ('pending', 'success', 'failed');
	EXCEPTION
		WHEN duplicate_object THEN null;
	END $$;

	DO $$ BEGIN
		CREATE TYPE report_status AS ENUM ('pending', 'reviewed', 'dismissed');
	EXCEPTION
		WHEN duplicate_object THEN null;
	END $$;

	CREATE TABLE IF NOT EXISTS users (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		role user_role NOT NULL,
		phone_number VARCHAR(20) UNIQUE NOT NULL,
		name VARCHAR(255) NOT NULL,
		location TEXT,
		profile_picture TEXT,
		whatsapp_number VARCHAR(20),
		language language_enum DEFAULT 'english',
		is_active BOOLEAN DEFAULT true,
		last_active_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS farmer_profiles (
		user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		is_verified_farmer BOOLEAN DEFAULT false,
		bank_account_details JSONB,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS buyer_profiles (
		user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
		buyer_type buyer_type NOT NULL,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS otps (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		phone_number VARCHAR(20) NOT NULL,
		otp_code VARCHAR(10) NOT NULL,
		expires_at TIMESTAMP NOT NULL,
		is_used BOOLEAN DEFAULT false,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS categories (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		name VARCHAR(255) NOT NULL UNIQUE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS commodities (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		category_id UUID REFERENCES categories(id),
		name VARCHAR(255) NOT NULL,
		default_picture TEXT,
		avg_market_price DECIMAL(10,2),
		default_quantities JSONB,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS listings (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		farmer_id UUID REFERENCES users(id) ON DELETE CASCADE,
		commodity_id UUID REFERENCES commodities(id) ON DELETE CASCADE,
		quantity DECIMAL(10,2) NOT NULL,
		price_tiers JSONB,
		min_order DECIMAL(10,2),
		location TEXT,
		images JSONB,
		is_available BOOLEAN DEFAULT true,
		status listing_status DEFAULT 'pending',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS favorite_listings (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		buyer_id UUID REFERENCES users(id) ON DELETE CASCADE,
		listing_id UUID REFERENCES listings(id) ON DELETE CASCADE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		UNIQUE(buyer_id, listing_id)
	);

	CREATE TABLE IF NOT EXISTS interests (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		listing_id UUID REFERENCES listings(id) ON DELETE CASCADE,
		buyer_id UUID REFERENCES users(id) ON DELETE CASCADE,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS orders (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		listing_id UUID REFERENCES listings(id) ON DELETE RESTRICT,
		buyer_id UUID REFERENCES users(id) ON DELETE RESTRICT,
		farmer_id UUID REFERENCES users(id) ON DELETE RESTRICT,
		quantity DECIMAL(10,2) NOT NULL,
		total_amount DECIMAL(10,2) NOT NULL,
		status order_status DEFAULT 'pending',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS bills (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		order_id UUID REFERENCES orders(id) ON DELETE CASCADE,
		bill_url TEXT,
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS payments (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		order_id UUID REFERENCES orders(id) ON DELETE CASCADE,
		method VARCHAR(50),
		status payment_status DEFAULT 'pending',
		transaction_id VARCHAR(255),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS reports (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		reporter_id UUID REFERENCES users(id) ON DELETE CASCADE,
		listing_id UUID REFERENCES listings(id) ON DELETE CASCADE,
		reason TEXT NOT NULL,
		status report_status DEFAULT 'pending',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);

	CREATE TABLE IF NOT EXISTS announcements (
		id UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
		admin_id UUID REFERENCES users(id) ON DELETE SET NULL,
		title VARCHAR(255) NOT NULL,
		content TEXT NOT NULL,
		target_role VARCHAR(50),
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`
	_, err := db.Pool.Exec(context.Background(), schema)
	return err
}
