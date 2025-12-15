package handlers

import (
	"encoding/json"
	"recorder-server/database"
	"recorder-server/models"
)

// ========== EpisodeStaff ==========

type CreateEpisodeStaffRequest struct {
	EpisodeID  uint            `json:"episodeId"`
	StaffID    uint            `json:"staffId"`
	Roles      models.IntSlice `json:"roles"`
	MainRoleID uint            `json:"mainRoleId"`
	Order      int             `json:"order"`
	OrderInUI  int             `json:"orderInUI"`
}

type UpdateEpisodeStaffRequest struct {
	ID         uint            `json:"id"`
	Roles      models.IntSlice `json:"roles"`
	MainRoleID uint            `json:"mainRoleId"`
	Order      int             `json:"order"`
	OrderInUI  int             `json:"orderInUI"`
}

func createEpisodeStaff(data json.RawMessage) WSResponse {
	var req CreateEpisodeStaffRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episodestaff:create", Success: false, Error: err.Error()}
	}

	episodeStaff := models.EpisodeStaff{
		EpisodeID:  req.EpisodeID,
		StaffID:    req.StaffID,
		Roles:      req.Roles,
		MainRoleID: req.MainRoleID,
		Order:      req.Order,
		OrderInUI:  req.OrderInUI,
	}

	if err := database.DB.Create(&episodeStaff).Error; err != nil {
		return WSResponse{Type: "episodestaff:create", Success: false, Error: err.Error()}
	}

	// Preload dla pełnych danych
	database.DB.Preload("Staff").Preload("MainRole").First(&episodeStaff, episodeStaff.ID)

	return WSResponse{Type: "episodestaff:create", Success: true, Data: episodeStaff}
}

func listEpisodeStaff(data json.RawMessage) WSResponse {
	var req struct {
		EpisodeID uint `json:"episodeId"`
	}
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episodestaff:list", Success: false, Error: err.Error()}
	}

	var episodeStaff []models.EpisodeStaff
	query := database.DB.Preload("Staff").Preload("MainRole").Order("order_in_ui ASC")

	if req.EpisodeID > 0 {
		query = query.Where("episode_id = ?", req.EpisodeID)
	}

	if err := query.Find(&episodeStaff).Error; err != nil {
		return WSResponse{Type: "episodestaff:list", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "episodestaff:list", Success: true, Data: episodeStaff}
}

func updateEpisodeStaff(data json.RawMessage) WSResponse {
	var req UpdateEpisodeStaffRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episodestaff:update", Success: false, Error: err.Error()}
	}

	var episodeStaff models.EpisodeStaff
	if err := database.DB.First(&episodeStaff, req.ID).Error; err != nil {
		return WSResponse{Type: "episodestaff:update", Success: false, Error: err.Error()}
	}

	episodeStaff.Roles = req.Roles
	episodeStaff.MainRoleID = req.MainRoleID
	episodeStaff.Order = req.Order
	episodeStaff.OrderInUI = req.OrderInUI

	if err := database.DB.Save(&episodeStaff).Error; err != nil {
		return WSResponse{Type: "episodestaff:update", Success: false, Error: err.Error()}
	}

	database.DB.Preload("Staff").Preload("MainRole").First(&episodeStaff, episodeStaff.ID)

	return WSResponse{Type: "episodestaff:update", Success: true, Data: episodeStaff}
}

func deleteEpisodeStaff(data json.RawMessage) WSResponse {
	var req IDRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episodestaff:delete", Success: false, Error: err.Error()}
	}

	if err := database.DB.Delete(&models.EpisodeStaff{}, req.ID).Error; err != nil {
		return WSResponse{Type: "episodestaff:delete", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "episodestaff:delete", Success: true}
}

// ========== EpisodeGuest ==========

type CreateEpisodeGuestRequest struct {
	EpisodeID  uint            `json:"episodeId"`
	GuestID    uint            `json:"guestId"`
	Roles      models.IntSlice `json:"roles"`
	MainRoleID uint            `json:"mainRoleId"`
	Order      int             `json:"order"`
	OrderInUI  int             `json:"orderInUI"`
}

type UpdateEpisodeGuestRequest struct {
	ID         uint            `json:"id"`
	Roles      models.IntSlice `json:"roles"`
	MainRoleID uint            `json:"mainRoleId"`
	Order      int             `json:"order"`
	OrderInUI  int             `json:"orderInUI"`
}

func createEpisodeGuest(data json.RawMessage) WSResponse {
	var req CreateEpisodeGuestRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episodeguest:create", Success: false, Error: err.Error()}
	}

	episodeGuest := models.EpisodeGuest{
		EpisodeID:  req.EpisodeID,
		GuestID:    req.GuestID,
		Roles:      req.Roles,
		MainRoleID: req.MainRoleID,
		Order:      req.Order,
		OrderInUI:  req.OrderInUI,
	}

	if err := database.DB.Create(&episodeGuest).Error; err != nil {
		return WSResponse{Type: "episodeguest:create", Success: false, Error: err.Error()}
	}

	database.DB.Preload("Guest").Preload("MainRole").First(&episodeGuest, episodeGuest.ID)

	return WSResponse{Type: "episodeguest:create", Success: true, Data: episodeGuest}
}

func listEpisodeGuests(data json.RawMessage) WSResponse {
	var req struct {
		EpisodeID uint `json:"episodeId"`
	}
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episodeguest:list", Success: false, Error: err.Error()}
	}

	var episodeGuests []models.EpisodeGuest
	query := database.DB.Preload("Guest").Preload("MainRole").Order("order_in_ui ASC")

	if req.EpisodeID > 0 {
		query = query.Where("episode_id = ?", req.EpisodeID)
	}

	if err := query.Find(&episodeGuests).Error; err != nil {
		return WSResponse{Type: "episodeguest:list", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "episodeguest:list", Success: true, Data: episodeGuests}
}

func updateEpisodeGuest(data json.RawMessage) WSResponse {
	var req UpdateEpisodeGuestRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episodeguest:update", Success: false, Error: err.Error()}
	}

	var episodeGuest models.EpisodeGuest
	if err := database.DB.First(&episodeGuest, req.ID).Error; err != nil {
		return WSResponse{Type: "episodeguest:update", Success: false, Error: err.Error()}
	}

	episodeGuest.Roles = req.Roles
	episodeGuest.MainRoleID = req.MainRoleID
	episodeGuest.Order = req.Order
	episodeGuest.OrderInUI = req.OrderInUI

	if err := database.DB.Save(&episodeGuest).Error; err != nil {
		return WSResponse{Type: "episodeguest:update", Success: false, Error: err.Error()}
	}

	database.DB.Preload("Guest").Preload("MainRole").First(&episodeGuest, episodeGuest.ID)

	return WSResponse{Type: "episodeguest:update", Success: true, Data: episodeGuest}
}

func deleteEpisodeGuest(data json.RawMessage) WSResponse {
	var req IDRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episodeguest:delete", Success: false, Error: err.Error()}
	}

	if err := database.DB.Delete(&models.EpisodeGuest{}, req.ID).Error; err != nil {
		return WSResponse{Type: "episodeguest:delete", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "episodeguest:delete", Success: true}
}
