package service

import (
	"context"
	"fmt"
	"math/rand"
	"time"

	"backend/internal/model"
	"backend/postgresql"
)

type Service struct {
	db *postgresql.DB
}

func NewService(dbClient *postgresql.DB) *Service {
	return &Service{db: dbClient}
}

// --- AUTH flow ---
func (s *Service) SendOTP(ctx context.Context, phone string) error {
	// Generate random 4-digit code (simulated)
	code := fmt.Sprintf("%04d", rand.Intn(10000))
	query := `INSERT INTO otps (phone_number, otp_code, expires_at) VALUES ($1, $2, $3)`
	_, err := s.db.Pool.Exec(ctx, query, phone, code, time.Now().Add(10*time.Minute))
	// Example: Normally we'd fire an SMS integration here via Twilio/etc
	fmt.Printf("SIMULATED SMS: Your OTP is %s for %s\n", code, phone)
	return err
}

func (s *Service) VerifyOTP(ctx context.Context, phone, code string) (string, error) {
	var id string
	query := `UPDATE otps SET is_used = true WHERE phone_number = $1 AND otp_code = $2 AND is_used = false AND expires_at > NOW() RETURNING id`
	// Since this is a hackathon stub, if it fails to find real OTP, assume mock '1234' works for ease
	if code != "1234" {
		err := s.db.Pool.QueryRow(ctx, query, phone, code).Scan(&id)
		if err != nil {
			return "", fmt.Errorf("invalid or expired OTP")
		}
	}

	// Fetch or Create user based on phone
	var userID string
	err := s.db.Pool.QueryRow(ctx, `SELECT id FROM users WHERE phone_number = $1`, phone).Scan(&userID)
	if err != nil {
		// Auto-register as buyer default on first creation
		err = s.db.Pool.QueryRow(ctx, `INSERT INTO users (phone_number, role, name) VALUES ($1, 'buyer', 'New User') RETURNING id`, phone).Scan(&userID)
		if err != nil {
			return "", err
		}
		// Create buyer profile
		s.db.Pool.Exec(ctx, `INSERT INTO buyer_profiles (user_id, buyer_type) VALUES ($1, 'individual')`, userID)
	}
	return userID, nil
}

// --- ADMIN ---
func (s *Service) CreateCategory(ctx context.Context, cat *model.Category) (string, error) {
	var id string
	err := s.db.Pool.QueryRow(ctx, `INSERT INTO categories (name) VALUES ($1) RETURNING id`, cat.Name).Scan(&id)
	return id, err
}

func (s *Service) CreateCommodity(ctx context.Context, c *model.Commodity) (string, error) {
	var id string
	query := `INSERT INTO commodities (category_id, name, default_picture, avg_market_price, default_quantities) 
	          VALUES ($1, $2, $3, $4, $5) RETURNING id`
	err := s.db.Pool.QueryRow(ctx, query, c.CategoryID, c.Name, c.DefaultPicture, c.AvgMarketPrice, c.DefaultQuantities).Scan(&id)
	return id, err
}

func (s *Service) GetUsers(ctx context.Context) ([]map[string]any, error) {
	rows, err := s.db.Pool.Query(ctx, `SELECT id, name, phone_number, role FROM users`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []map[string]any
	for rows.Next() {
		var id, name, phone, role string
		if err := rows.Scan(&id, &name, &phone, &role); err == nil {
			users = append(users, map[string]any{"id": id, "name": name, "phone": phone, "role": role})
		}
	}
	return users, nil
}

func (s *Service) VerifyFarmer(ctx context.Context, userID string) error {
	_, err := s.db.Pool.Exec(ctx, `UPDATE farmer_profiles SET is_verified_farmer = true WHERE user_id = $1`, userID)
	return err
}

func (s *Service) UpdateListingStatus(ctx context.Context, listingID string, status string) error {
	_, err := s.db.Pool.Exec(ctx, `UPDATE listings SET status = $1 WHERE id = $2`, status, listingID)
	return err
}

// --- FARMER / BUYER PROFILE ---
func (s *Service) GetUserProfile(ctx context.Context, id string) (map[string]any, error) {
	var name, phone, role string
	err := s.db.Pool.QueryRow(ctx, `SELECT name, phone_number, role FROM users WHERE id = $1`, id).Scan(&name, &phone, &role)
	return map[string]any{"id": id, "name": name, "phone": phone, "role": role}, err
}

func (s *Service) UpdateFarmerProfile(ctx context.Context, id string, p *model.UpdateProfileReq) error {
	_, err := s.db.Pool.Exec(ctx, `UPDATE users SET name = $1, location = $2, profile_picture = $3, whatsapp_number = $4, language = $5 WHERE id = $6`,
		p.Name, p.Location, p.ProfilePicture, p.WhatsappNumber, p.Language, id)
	return err
}

func (s *Service) UpdateBuyerProfile(ctx context.Context, id string, p *model.UpdateProfileReq) error {
	_, err := s.db.Pool.Exec(ctx, `UPDATE users SET name = $1, location = $2, profile_picture = $3, whatsapp_number = $4, language = $5 WHERE id = $6`,
		p.Name, p.Location, p.ProfilePicture, p.WhatsappNumber, p.Language, id)
	// Optionally update buyer_profiles.buyer_type
	if p.BuyerType != "" {
		s.db.Pool.Exec(ctx, `UPDATE buyer_profiles SET buyer_type = $1 WHERE user_id = $2`, p.BuyerType, id)
	}
	return err
}

// --- LISTINGS ---
func (s *Service) CreateListing(ctx context.Context, l *model.Listing) (string, error) {
	var id string
	query := `INSERT INTO listings (farmer_id, commodity_id, quantity, price_tiers, min_order, location, images) 
			  VALUES ($1, $2, $3, $4, $5, $6, $7) RETURNING id`
	// Enforcing default farmer_id format since it might be empty without auth middleware
	fId := l.FarmerID
	if fId == "" {
		fId = "00000000-0000-0000-0000-000000000000" // A dummy fallback for development if needed
	}
	err := s.db.Pool.QueryRow(ctx, query, fId, l.CommodityID, l.Quantity, l.PriceTiers, l.MinOrder, l.Location, l.Images).Scan(&id)
	return id, err
}

func (s *Service) GetAllListings(ctx context.Context) ([]model.Listing, error) {
	rows, err := s.db.Pool.Query(ctx, `SELECT id, farmer_id, commodity_id, quantity, location, is_available FROM listings WHERE status = 'approved' OR status = 'pending'`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []model.Listing
	for rows.Next() {
		var l model.Listing
		if err := rows.Scan(&l.ID, &l.FarmerID, &l.CommodityID, &l.Quantity, &l.Location, &l.IsAvailable); err == nil {
			data = append(data, l)
		}
	}
	return data, nil
}

func (s *Service) GetListingsByFarmer(ctx context.Context, farmerID string) ([]model.Listing, error) {
	rows, err := s.db.Pool.Query(ctx, `SELECT id, commodity_id, quantity, is_available FROM listings WHERE farmer_id = $1`, farmerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []model.Listing
	for rows.Next() {
		var l model.Listing
		if err := rows.Scan(&l.ID, &l.CommodityID, &l.Quantity, &l.IsAvailable); err == nil {
			data = append(data, l)
		}
	}
	return data, nil
}

func (s *Service) DeleteListing(ctx context.Context, id string) error {
	_, err := s.db.Pool.Exec(ctx, `DELETE FROM listings WHERE id = $1`, id)
	return err
}

func (s *Service) UpdateListingAvailability(ctx context.Context, id string, isAvailable bool) error {
	_, err := s.db.Pool.Exec(ctx, `UPDATE listings SET is_available = $1 WHERE id = $2`, isAvailable, id)
	return err
}

// --- INTEREST / FAVORITE ---
func (s *Service) CreateInterest(ctx context.Context, buyerID, listingID string) error {
	_, err := s.db.Pool.Exec(ctx, `INSERT INTO interests (buyer_id, listing_id) VALUES ($1, $2)`, buyerID, listingID)
	return err
}

func (s *Service) AddFavorite(ctx context.Context, buyerID, listingID string) error {
	_, err := s.db.Pool.Exec(ctx, `INSERT INTO favorite_listings (buyer_id, listing_id) VALUES ($1, $2)`, buyerID, listingID)
	return err
}

func (s *Service) GetFavorites(ctx context.Context, buyerID string) ([]string, error) {
	rows, err := s.db.Pool.Query(ctx, `SELECT listing_id FROM favorite_listings WHERE buyer_id = $1`, buyerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err == nil {
			ids = append(ids, id)
		}
	}
	return ids, nil
}

// --- ORDERS ---
func (s *Service) CreateOrder(ctx context.Context, o *model.Order) (string, error) {
	var id string
	query := `INSERT INTO orders (listing_id, buyer_id, farmer_id, quantity, total_amount) VALUES ($1, $2, $3, $4, $5) RETURNING id`
	fId := o.FarmerID
	if fId == "" {
		fId = "00000000-0000-0000-0000-000000000000" // A dummy fallback for development if needed
	}
	err := s.db.Pool.QueryRow(ctx, query, o.ListingID, o.BuyerID, fId, o.Quantity, o.TotalAmount).Scan(&id)
	return id, err
}

func (s *Service) GetOrdersForFarmer(ctx context.Context, farmerID string) ([]model.Order, error) {
	rows, err := s.db.Pool.Query(ctx, `SELECT id, listing_id, buyer_id, quantity, total_amount, status FROM orders WHERE farmer_id = $1`, farmerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []model.Order
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.ListingID, &o.BuyerID, &o.Quantity, &o.TotalAmount, &o.Status); err == nil {
			data = append(data, o)
		}
	}
	return data, nil
}

func (s *Service) GetOrdersForBuyer(ctx context.Context, buyerID string) ([]model.Order, error) {
	rows, err := s.db.Pool.Query(ctx, `SELECT id, listing_id, farmer_id, quantity, total_amount, status FROM orders WHERE buyer_id = $1`, buyerID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var data []model.Order
	for rows.Next() {
		var o model.Order
		if err := rows.Scan(&o.ID, &o.ListingID, &o.FarmerID, &o.Quantity, &o.TotalAmount, &o.Status); err == nil {
			data = append(data, o)
		}
	}
	return data, nil
}
