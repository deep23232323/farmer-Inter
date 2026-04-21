package handler

import (
	"net/http"

	"backend/internal/model"
	"backend/internal/service"

	"github.com/gin-gonic/gin"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// --- Auth ---
func (h *Handler) SendOTP(c *gin.Context) {
	var req model.SendOTPReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.SendOTP(c.Request.Context(), req.Phone); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "OTP sent successfully"})
}

func (h *Handler) VerifyOTP(c *gin.Context) {
	var req model.VerifyOTPReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	user, err := h.svc.VerifyOTP(c.Request.Context(), req.Phone, req.Code)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Invalid OTP"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "OTP Verified", "user_id": user, "token": "dummy-jwt-" + user})
}

// --- Admin ---
func (h *Handler) CreateCategory(c *gin.Context) {
	var req model.Category
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := h.svc.CreateCategory(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id, "message": "Category created"})
}

func (h *Handler) CreateCommodity(c *gin.Context) {
	var req model.Commodity
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	id, err := h.svc.CreateCommodity(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id, "message": "Commodity created"})
}

func (h *Handler) GetUsers(c *gin.Context) {
	users, err := h.svc.GetUsers(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, users)
}

func (h *Handler) VerifyFarmer(c *gin.Context) {
	userID := c.Param("id")
	if err := h.svc.VerifyFarmer(c.Request.Context(), userID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Farmer verified"})
}

func (h *Handler) UpdateListingStatus(c *gin.Context) {
	listingID := c.Param("id")
	var req struct{ Status string `json:"status"` }
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateListingStatus(c.Request.Context(), listingID, req.Status); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Listing status updated"})
}

func (h *Handler) CreateAnnouncement(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Announcement created logic"})
}

// --- Farmer ---
func (h *Handler) GetFarmerProfile(c *gin.Context) {
	userID := c.GetHeader("User-ID") // Dummy auth extraction
	profile, err := h.svc.GetUserProfile(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Profile not found"})
		return
	}
	c.JSON(http.StatusOK, profile)
}

func (h *Handler) UpdateFarmerProfile(c *gin.Context) {
	userID := c.GetHeader("User-ID")
	var req model.UpdateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateFarmerProfile(c.Request.Context(), userID, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Profile updated"})
}

func (h *Handler) CreateListing(c *gin.Context) {
	userID := c.GetHeader("User-ID")
	var req model.Listing
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.FarmerID = userID
	id, err := h.svc.CreateListing(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id, "message": "Listing created"})
}

func (h *Handler) GetFarmerListings(c *gin.Context) {
	userID := c.GetHeader("User-ID")
	listings, err := h.svc.GetListingsByFarmer(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, listings)
}

func (h *Handler) UpdateListing(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Listing updated logic"})
}

func (h *Handler) DeleteListing(c *gin.Context) {
	err := h.svc.DeleteListing(c.Request.Context(), c.Param("id"))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Listing deleted"})
}

func (h *Handler) UpdateListingAvailability(c *gin.Context) {
	var req struct{ IsAvailable bool `json:"is_available"` }
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	err := h.svc.UpdateListingAvailability(c.Request.Context(), c.Param("id"), req.IsAvailable)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Listing availability updated"})
}

func (h *Handler) GetFarmerOrders(c *gin.Context) {
	userID := c.GetHeader("User-ID")
	orders, err := h.svc.GetOrdersForFarmer(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orders)
}

func (h *Handler) GenerateBill(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"message": "Bill PDF generation dummy"})
}

// --- Buyer ---
func (h *Handler) GetBuyerProfile(c *gin.Context) {
	h.GetFarmerProfile(c) // Reuses same unified logic
}

func (h *Handler) UpdateBuyerProfile(c *gin.Context) {
	userID := c.GetHeader("User-ID")
	var req model.UpdateProfileReq
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.UpdateBuyerProfile(c.Request.Context(), userID, &req); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "Profile updated"})
}

func (h *Handler) GetAllListings(c *gin.Context) {
	listings, err := h.svc.GetAllListings(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, listings)
}

func (h *Handler) CreateInterest(c *gin.Context) {
	userID := c.GetHeader("User-ID")
	var req struct{ ListingID string `json:"listing_id"` }
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.CreateInterest(c.Request.Context(), userID, req.ListingID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Interest marked!"})
}

func (h *Handler) AddFavorite(c *gin.Context) {
	userID := c.GetHeader("User-ID")
	var req struct{ ListingID string `json:"listing_id"` }
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	if err := h.svc.AddFavorite(c.Request.Context(), userID, req.ListingID); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"message": "Added to favorites!"})
}

func (h *Handler) GetFavorites(c *gin.Context) {
	userID := c.GetHeader("User-ID")
	favs, err := h.svc.GetFavorites(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, favs)
}

func (h *Handler) CreateOrder(c *gin.Context) {
	userID := c.GetHeader("User-ID")
	var req model.Order
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	req.BuyerID = userID
	id, err := h.svc.CreateOrder(c.Request.Context(), &req)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"id": id, "message": "Order placed!"})
}

func (h *Handler) GetBuyerOrders(c *gin.Context) {
	userID := c.GetHeader("User-ID")
	orders, err := h.svc.GetOrdersForBuyer(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, orders)
}
