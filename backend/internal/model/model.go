package model

import "time"

// Auth
type SendOTPReq struct {
	Phone string `json:"phone" binding:"required"`
}

type VerifyOTPReq struct {
	Phone string `json:"phone" binding:"required"`
	Code  string `json:"code" binding:"required"`
}

// User Profiles
type UpdateProfileReq struct {
	Name            string `json:"name"`
	Location        string `json:"location"`
	ProfilePicture  string `json:"profile_picture"`
	WhatsappNumber  string `json:"whatsapp_number"`
	Language        string `json:"language"`
	BankDetails     any    `json:"bank_details"` // For farmers
	BuyerType       string `json:"buyer_type"`   // For buyers
}

// Global Entities
type Category struct {
	ID        string    `json:"id"`
	Name      string    `json:"name" binding:"required"`
	CreatedAt time.Time `json:"created_at"`
}

type Commodity struct {
	ID                string    `json:"id"`
	CategoryID        string    `json:"category_id" binding:"required"`
	Name              string    `json:"name" binding:"required"`
	DefaultPicture    string    `json:"default_picture"`
	AvgMarketPrice    float64   `json:"avg_market_price"`
	DefaultQuantities any       `json:"default_quantities"`
	CreatedAt         time.Time `json:"created_at"`
}

type Listing struct {
	ID          string    `json:"id"`
	FarmerID    string    `json:"farmer_id"`
	CommodityID string    `json:"commodity_id" binding:"required"`
	Quantity    float64   `json:"quantity" binding:"required"`
	PriceTiers  any       `json:"price_tiers"`
	MinOrder    float64   `json:"min_order"`
	Location    string    `json:"location"`
	Images      any       `json:"images"`
	IsAvailable bool      `json:"is_available"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}

type Order struct {
	ID          string    `json:"id"`
	ListingID   string    `json:"listing_id" binding:"required"`
	BuyerID     string    `json:"buyer_id" binding:"required"`
	FarmerID    string    `json:"farmer_id" binding:"required"`
	Quantity    float64   `json:"quantity" binding:"required"`
	TotalAmount float64   `json:"total_amount" binding:"required"`
	Status      string    `json:"status"`
	CreatedAt   time.Time `json:"created_at"`
}
