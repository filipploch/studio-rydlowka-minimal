package handlers

import (
	"encoding/json"
	"recorder-server/database"
	"recorder-server/models"
)

type CreateStaffTypeRequest struct {
	Name string `json:"name"`
}

func createStaffType(data json.RawMessage) WSResponse {
	var req CreateStaffTypeRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "stafftype:create", Success: false, Error: err.Error()}
	}

	staffType := models.StaffType{
		Name: req.Name,
	}

	if err := database.DB.Create(&staffType).Error; err != nil {
		return WSResponse{Type: "stafftype:create", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "stafftype:create", Success: true, Data: staffType}
}

func listStaffTypes() WSResponse {
	var staffTypes []models.StaffType
	if err := database.DB.Order("name ASC").Find(&staffTypes).Error; err != nil {
		return WSResponse{Type: "stafftype:list", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "stafftype:list", Success: true, Data: staffTypes}
}

func deleteStaffType(data json.RawMessage) WSResponse {
	var req IDRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "stafftype:delete", Success: false, Error: err.Error()}
	}

	if err := database.DB.Delete(&models.StaffType{}, req.ID).Error; err != nil {
		return WSResponse{Type: "stafftype:delete", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "stafftype:delete", Success: true}
}
