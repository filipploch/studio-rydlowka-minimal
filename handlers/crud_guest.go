package handlers

import (
	"encoding/json"
	"recorder-server/database"
	"recorder-server/models"
)

type CreateGuestRequest struct {
	FirstName string `json:"firstName"`
	Nick      string `json:"nick"`
	LastName  string `json:"lastName"`
}

type UpdateGuestRequest struct {
	ID        uint   `json:"id"`
	FirstName string `json:"firstName"`
	Nick      string `json:"nick"`
	LastName  string `json:"lastName"`
}

func createGuest(data json.RawMessage) WSResponse {
	var req CreateGuestRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "guest:create", Success: false, Error: err.Error()}
	}

	guest := models.Guest{
		FirstName: req.FirstName,
		Nick:      req.Nick,
		LastName:  req.LastName,
	}

	if err := database.DB.Create(&guest).Error; err != nil {
		return WSResponse{Type: "guest:create", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "guest:create", Success: true, Data: guest}
}

func listGuests() WSResponse {
	var guests []models.Guest
	if err := database.DB.Order("last_name ASC, first_name ASC").Find(&guests).Error; err != nil {
		return WSResponse{Type: "guest:list", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "guest:list", Success: true, Data: guests}
}

func getGuest(data json.RawMessage) WSResponse {
	var req IDRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "guest:get", Success: false, Error: err.Error()}
	}

	var guest models.Guest
	if err := database.DB.First(&guest, req.ID).Error; err != nil {
		return WSResponse{Type: "guest:get", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "guest:get", Success: true, Data: guest}
}

func updateGuest(data json.RawMessage) WSResponse {
	var req UpdateGuestRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "guest:update", Success: false, Error: err.Error()}
	}

	var guest models.Guest
	if err := database.DB.First(&guest, req.ID).Error; err != nil {
		return WSResponse{Type: "guest:update", Success: false, Error: err.Error()}
	}

	guest.FirstName = req.FirstName
	guest.Nick = req.Nick
	guest.LastName = req.LastName

	if err := database.DB.Save(&guest).Error; err != nil {
		return WSResponse{Type: "guest:update", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "guest:update", Success: true, Data: guest}
}

func deleteGuest(data json.RawMessage) WSResponse {
	var req IDRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "guest:delete", Success: false, Error: err.Error()}
	}

	if err := database.DB.Delete(&models.Guest{}, req.ID).Error; err != nil {
		return WSResponse{Type: "guest:delete", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "guest:delete", Success: true}
}
