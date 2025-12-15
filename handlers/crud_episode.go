package handlers

import (
	"encoding/json"
	"log"
	"recorder-server/database"
	"recorder-server/models"
	"time"
)

type CreateEpisodeRequest struct {
	Number    int       `json:"number"`
	SeasonID  uint      `json:"seasonId"`
	Date      time.Time `json:"date"`
	IsCurrent bool      `json:"isCurrent"`
	Title     string    `json:"title"`
}

type UpdateEpisodeRequest struct {
	ID        uint      `json:"id"`
	Number    int       `json:"number"`
	SeasonID  uint      `json:"seasonId"`
	Date      time.Time `json:"date"`
	IsCurrent bool      `json:"isCurrent"`
	Title     string    `json:"title"`
}

func createEpisode(data json.RawMessage) WSResponse {
	var req CreateEpisodeRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episode:create", Success: false, Error: err.Error()}
	}

	episode := models.Episode{
		Number:    req.Number,
		SeasonID:  req.SeasonID,
		Date:      req.Date,
		IsCurrent: req.IsCurrent,
		Title:     req.Title,
	}

	if err := database.DB.Create(&episode).Error; err != nil {
		return WSResponse{Type: "episode:create", Success: false, Error: err.Error()}
	}

	// DODAJ - Utwórz folder dla mediów odcinka
	if err := CreateEpisodeMediaFolder(episode.Number); err != nil {
		log.Printf("Warning: Failed to create media folder for episode %d: %v", episode.Number, err)
	}

	// Załaduj Season bez Episodes
	database.DB.Select("id", "number", "name", "created_at", "updated_at").First(&episode.Season, episode.SeasonID)

	return WSResponse{Type: "episode:create", Success: true, Data: episode}
}

func listEpisodes() WSResponse {
	var episodes []models.Episode
	if err := database.DB.Preload("Season").Order("number DESC").Find(&episodes).Error; err != nil {
		return WSResponse{Type: "episode:list", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "episode:list", Success: true, Data: episodes}
}

func getEpisode(data json.RawMessage) WSResponse {
	var req IDRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episode:get", Success: false, Error: err.Error()}
	}

	var episode models.Episode
	if err := database.DB.
		Preload("Season").
		Preload("EpisodeStaff.Staff").
		Preload("EpisodeStaff.MainRole").
		Preload("EpisodeGuests.Guest").
		Preload("EpisodeGuests.MainRole").
		Preload("EpisodeVideos.Video").
		First(&episode, req.ID).Error; err != nil {
		return WSResponse{Type: "episode:get", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "episode:get", Success: true, Data: episode}
}

func updateEpisode(data json.RawMessage) WSResponse {
	var req UpdateEpisodeRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episode:update", Success: false, Error: err.Error()}
	}

	var episode models.Episode
	if err := database.DB.First(&episode, req.ID).Error; err != nil {
		return WSResponse{Type: "episode:update", Success: false, Error: err.Error()}
	}

	episode.Number = req.Number
	episode.SeasonID = req.SeasonID
	episode.Date = req.Date
	episode.IsCurrent = req.IsCurrent
	episode.Title = req.Title

	if err := database.DB.Save(&episode).Error; err != nil {
		return WSResponse{Type: "episode:update", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "episode:update", Success: true, Data: episode}
}

func deleteEpisode(data json.RawMessage) WSResponse {
	var req IDRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episode:delete", Success: false, Error: err.Error()}
	}

	if err := database.DB.Delete(&models.Episode{}, req.ID).Error; err != nil {
		return WSResponse{Type: "episode:delete", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "episode:delete", Success: true}
}

func setCurrentEpisode(data json.RawMessage) WSResponse {
	var req IDRequest
	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episode:set_current", Success: false, Error: err.Error()}
	}

	// Hook w db.go już obsługuje ustawienie pozostałych na false
	var episode models.Episode
	if err := database.DB.First(&episode, req.ID).Error; err != nil {
		return WSResponse{Type: "episode:set_current", Success: false, Error: err.Error()}
	}

	episode.IsCurrent = true
	if err := database.DB.Save(&episode).Error; err != nil {
		return WSResponse{Type: "episode:set_current", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "episode:set_current", Success: true, Data: episode}
}
