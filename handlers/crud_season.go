package handlers

import (
	"encoding/json"
	"recorder-server/database"
	"recorder-server/models"
)

type CreateSeasonRequest struct {
	Number int    `json:"number"`
	Name   string `json:"name"`
}

type UpdateSeasonRequest struct {
	ID     uint   `json:"id"`
	Number int    `json:"number"`
	Name   string `json:"name"`
}

func createSeason(data json.RawMessage) WSResponse {
	var req CreateSeasonRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "season:create", Success: false, Error: err.Error()}
	}

	season := models.Season{
		Number: req.Number,
		Name:   req.Name,
	}

	if err := database.DB.Create(&season).Error; err != nil {
		return WSResponse{Type: "season:create", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "season:create", Success: true, Data: season}
}

func listSeasons() WSResponse {
	var seasons []models.Season
	if err := database.DB.Order("number ASC").Find(&seasons).Error; err != nil {
		return WSResponse{Type: "season:list", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "season:list", Success: true, Data: seasons}
}

func getSeason(data json.RawMessage) WSResponse {
	var req IDRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "season:get", Success: false, Error: err.Error()}
	}

	var season models.Season
	if err := database.DB.Preload("Episodes").First(&season, req.ID).Error; err != nil {
		return WSResponse{Type: "season:get", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "season:get", Success: true, Data: season}
}

func updateSeason(data json.RawMessage) WSResponse {
	var req UpdateSeasonRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "season:update", Success: false, Error: err.Error()}
	}

	var season models.Season
	if err := database.DB.First(&season, req.ID).Error; err != nil {
		return WSResponse{Type: "season:update", Success: false, Error: err.Error()}
	}

	season.Number = req.Number
	season.Name = req.Name

	if err := database.DB.Save(&season).Error; err != nil {
		return WSResponse{Type: "season:update", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "season:update", Success: true, Data: season}
}

func deleteSeason(data json.RawMessage) WSResponse {
	var req IDRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "season:delete", Success: false, Error: err.Error()}
	}

	if err := database.DB.Delete(&models.Season{}, req.ID).Error; err != nil {
		return WSResponse{Type: "season:delete", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "season:delete", Success: true}
}
