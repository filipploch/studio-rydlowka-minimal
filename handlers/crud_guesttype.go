package handlers

import (
	"encoding/json"
	"recorder-server/database"
	"recorder-server/models"
)

type CreateGuestTypeRequest struct {
	Name string `json:"name"`
}

func createGuestType(data json.RawMessage) WSResponse {
	var req CreateGuestTypeRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "guesttype:create", Success: false, Error: err.Error()}
	}

	guestType := models.GuestType{
		Name: req.Name,
	}

	if err := database.DB.Create(&guestType).Error; err != nil {
		return WSResponse{Type: "guesttype:create", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "guesttype:create", Success: true, Data: guestType}
}

func listGuestTypes() WSResponse {
	var guestTypes []models.GuestType
	if err := database.DB.Order("name ASC").Find(&guestTypes).Error; err != nil {
		return WSResponse{Type: "guesttype:list", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "guesttype:list", Success: true, Data: guestTypes}
}

func deleteGuestType(data json.RawMessage) WSResponse {
	var req IDRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "guesttype:delete", Success: false, Error: err.Error()}
	}

	if err := database.DB.Delete(&models.GuestType{}, req.ID).Error; err != nil {
		return WSResponse{Type: "guesttype:delete", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "guesttype:delete", Success: true}
}
