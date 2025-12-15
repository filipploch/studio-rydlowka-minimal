package handlers

import (
	"encoding/json"
	"recorder-server/database"
	"recorder-server/models"
)

type CreateStaffRequest struct {
	FirstName string `json:"firstName"`
	Nick      string `json:"nick"`
	LastName  string `json:"lastName"`
}

type UpdateStaffRequest struct {
	ID        uint   `json:"id"`
	FirstName string `json:"firstName"`
	Nick      string `json:"nick"`
	LastName  string `json:"lastName"`
}

func createStaff(data json.RawMessage) WSResponse {
	var req CreateStaffRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "staff:create", Success: false, Error: err.Error()}
	}

	staff := models.Staff{
		FirstName: req.FirstName,
		Nick:      req.Nick,
		LastName:  req.LastName,
	}

	if err := database.DB.Create(&staff).Error; err != nil {
		return WSResponse{Type: "staff:create", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "staff:create", Success: true, Data: staff}
}

func listStaff() WSResponse {
	var staff []models.Staff
	if err := database.DB.Order("last_name ASC, first_name ASC").Find(&staff).Error; err != nil {
		return WSResponse{Type: "staff:list", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "staff:list", Success: true, Data: staff}
}

func getStaff(data json.RawMessage) WSResponse {
	var req IDRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "staff:get", Success: false, Error: err.Error()}
	}

	var staff models.Staff
	if err := database.DB.First(&staff, req.ID).Error; err != nil {
		return WSResponse{Type: "staff:get", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "staff:get", Success: true, Data: staff}
}

func updateStaff(data json.RawMessage) WSResponse {
	var req UpdateStaffRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "staff:update", Success: false, Error: err.Error()}
	}

	var staff models.Staff
	if err := database.DB.First(&staff, req.ID).Error; err != nil {
		return WSResponse{Type: "staff:update", Success: false, Error: err.Error()}
	}

	staff.FirstName = req.FirstName
	staff.Nick = req.Nick
	staff.LastName = req.LastName

	if err := database.DB.Save(&staff).Error; err != nil {
		return WSResponse{Type: "staff:update", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "staff:update", Success: true, Data: staff}
}

func deleteStaff(data json.RawMessage) WSResponse {
	var req IDRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "staff:delete", Success: false, Error: err.Error()}
	}

	if err := database.DB.Delete(&models.Staff{}, req.ID).Error; err != nil {
		return WSResponse{Type: "staff:delete", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "staff:delete", Success: true}
}
