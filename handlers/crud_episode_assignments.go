package handlers

import (
	"encoding/json"
	"recorder-server/database"
	"recorder-server/models"
)

// ========== Assign Staff to Current Episode ==========

func handleAssignStaffToCurrentEpisode(data json.RawMessage) WSResponse {
	var req struct {
		StaffID    uint `json:"staffId"`
		RoleTypeID uint `json:"roleTypeId"`
		Order      int  `json:"order"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episode:assign_staff", Success: false, Error: err.Error()}
	}

	// Znajdź aktualny odcinek
	var currentEpisode models.Episode
	if err := database.DB.Where("is_current = ?", true).First(&currentEpisode).Error; err != nil {
		return WSResponse{Type: "episode:assign_staff", Success: false, Error: "No current episode found"}
	}

	// Sprawdź czy Staff już nie jest przypisany
	var existingAssignment models.EpisodeStaff
	err := database.DB.Where("episode_id = ? AND staff_id = ?", currentEpisode.ID, req.StaffID).First(&existingAssignment).Error

	if err == nil {
		// Już istnieje - zaktualizuj
		existingAssignment.Roles = models.IntSlice{req.RoleTypeID}
		existingAssignment.MainRoleID = req.RoleTypeID
		existingAssignment.Order = req.Order
		existingAssignment.OrderInUI = req.Order // Na razie to samo

		if err := database.DB.Save(&existingAssignment).Error; err != nil {
			return WSResponse{Type: "episode:assign_staff", Success: false, Error: err.Error()}
		}

		database.DB.Preload("Staff").Preload("MainRole").First(&existingAssignment, existingAssignment.ID)
		return WSResponse{Type: "episode:assign_staff", Success: true, Data: existingAssignment}
	}

	// Nie istnieje - utwórz nowy
	episodeStaff := models.EpisodeStaff{
		EpisodeID:  currentEpisode.ID,
		StaffID:    req.StaffID,
		Roles:      models.IntSlice{req.RoleTypeID},
		MainRoleID: req.RoleTypeID,
		Order:      req.Order,
		OrderInUI:  req.Order, // Na razie to samo
	}

	if err := database.DB.Create(&episodeStaff).Error; err != nil {
		return WSResponse{Type: "episode:assign_staff", Success: false, Error: err.Error()}
	}

	database.DB.Preload("Staff").Preload("MainRole").First(&episodeStaff, episodeStaff.ID)
	return WSResponse{Type: "episode:assign_staff", Success: true, Data: episodeStaff}
}

func handleUnassignStaffFromCurrentEpisode(data json.RawMessage) WSResponse {
	var req struct {
		StaffID uint `json:"staffId"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episode:unassign_staff", Success: false, Error: err.Error()}
	}

	// Znajdź aktualny odcinek
	var currentEpisode models.Episode
	if err := database.DB.Where("is_current = ?", true).First(&currentEpisode).Error; err != nil {
		return WSResponse{Type: "episode:unassign_staff", Success: false, Error: "No current episode found"}
	}

	// Usuń przypisanie
	if err := database.DB.Where("episode_id = ? AND staff_id = ?", currentEpisode.ID, req.StaffID).Delete(&models.EpisodeStaff{}).Error; err != nil {
		return WSResponse{Type: "episode:unassign_staff", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "episode:unassign_staff", Success: true}
}

func handleUpdateStaffOrder(data json.RawMessage) WSResponse {
	var req struct {
		StaffID uint `json:"staffId"`
		Order   int  `json:"order"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episode:update_staff_order", Success: false, Error: err.Error()}
	}

	// Znajdź aktualny odcinek
	var currentEpisode models.Episode
	if err := database.DB.Where("is_current = ?", true).First(&currentEpisode).Error; err != nil {
		return WSResponse{Type: "episode:update_staff_order", Success: false, Error: "No current episode found"}
	}

	// Zaktualizuj Order
	var episodeStaff models.EpisodeStaff
	if err := database.DB.Where("episode_id = ? AND staff_id = ?", currentEpisode.ID, req.StaffID).First(&episodeStaff).Error; err != nil {
		return WSResponse{Type: "episode:update_staff_order", Success: false, Error: "Staff not assigned to current episode"}
	}

	episodeStaff.Order = req.Order
	episodeStaff.OrderInUI = req.Order // Na razie to samo

	if err := database.DB.Save(&episodeStaff).Error; err != nil {
		return WSResponse{Type: "episode:update_staff_order", Success: false, Error: err.Error()}
	}

	database.DB.Preload("Staff").Preload("MainRole").First(&episodeStaff, episodeStaff.ID)
	return WSResponse{Type: "episode:update_staff_order", Success: true, Data: episodeStaff}
}

// ========== Assign Guest to Current Episode ==========

func handleAssignGuestToCurrentEpisode(data json.RawMessage) WSResponse {
	var req struct {
		GuestID    uint `json:"guestId"`
		RoleTypeID uint `json:"roleTypeId"`
		Order      int  `json:"order"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episode:assign_guest", Success: false, Error: err.Error()}
	}

	// Znajdź aktualny odcinek
	var currentEpisode models.Episode
	if err := database.DB.Where("is_current = ?", true).First(&currentEpisode).Error; err != nil {
		return WSResponse{Type: "episode:assign_guest", Success: false, Error: "No current episode found"}
	}

	// Sprawdź czy Guest już nie jest przypisany
	var existingAssignment models.EpisodeGuest
	err := database.DB.Where("episode_id = ? AND guest_id = ?", currentEpisode.ID, req.GuestID).First(&existingAssignment).Error

	if err == nil {
		// Już istnieje - zaktualizuj
		existingAssignment.Roles = models.IntSlice{req.RoleTypeID}
		existingAssignment.MainRoleID = req.RoleTypeID
		existingAssignment.Order = req.Order
		existingAssignment.OrderInUI = req.Order

		if err := database.DB.Save(&existingAssignment).Error; err != nil {
			return WSResponse{Type: "episode:assign_guest", Success: false, Error: err.Error()}
		}

		database.DB.Preload("Guest").Preload("MainRole").First(&existingAssignment, existingAssignment.ID)
		return WSResponse{Type: "episode:assign_guest", Success: true, Data: existingAssignment}
	}

	// Nie istnieje - utwórz nowy
	episodeGuest := models.EpisodeGuest{
		EpisodeID:  currentEpisode.ID,
		GuestID:    req.GuestID,
		Roles:      models.IntSlice{req.RoleTypeID},
		MainRoleID: req.RoleTypeID,
		Order:      req.Order,
		OrderInUI:  req.Order,
	}

	if err := database.DB.Create(&episodeGuest).Error; err != nil {
		return WSResponse{Type: "episode:assign_guest", Success: false, Error: err.Error()}
	}

	database.DB.Preload("Guest").Preload("MainRole").First(&episodeGuest, episodeGuest.ID)
	return WSResponse{Type: "episode:assign_guest", Success: true, Data: episodeGuest}
}

func handleUnassignGuestFromCurrentEpisode(data json.RawMessage) WSResponse {
	var req struct {
		GuestID uint `json:"guestId"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episode:unassign_guest", Success: false, Error: err.Error()}
	}

	// Znajdź aktualny odcinek
	var currentEpisode models.Episode
	if err := database.DB.Where("is_current = ?", true).First(&currentEpisode).Error; err != nil {
		return WSResponse{Type: "episode:unassign_guest", Success: false, Error: "No current episode found"}
	}

	// Usuń przypisanie
	if err := database.DB.Where("episode_id = ? AND guest_id = ?", currentEpisode.ID, req.GuestID).Delete(&models.EpisodeGuest{}).Error; err != nil {
		return WSResponse{Type: "episode:unassign_guest", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "episode:unassign_guest", Success: true}
}

func handleUpdateGuestOrder(data json.RawMessage) WSResponse {
	var req struct {
		GuestID uint `json:"guestId"`
		Order   int  `json:"order"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episode:update_guest_order", Success: false, Error: err.Error()}
	}

	// Znajdź aktualny odcinek
	var currentEpisode models.Episode
	if err := database.DB.Where("is_current = ?", true).First(&currentEpisode).Error; err != nil {
		return WSResponse{Type: "episode:update_guest_order", Success: false, Error: "No current episode found"}
	}

	// Zaktualizuj Order
	var episodeGuest models.EpisodeGuest
	if err := database.DB.Where("episode_id = ? AND guest_id = ?", currentEpisode.ID, req.GuestID).First(&episodeGuest).Error; err != nil {
		return WSResponse{Type: "episode:update_guest_order", Success: false, Error: "Guest not assigned to current episode"}
	}

	episodeGuest.Order = req.Order
	episodeGuest.OrderInUI = req.Order

	if err := database.DB.Save(&episodeGuest).Error; err != nil {
		return WSResponse{Type: "episode:update_guest_order", Success: false, Error: err.Error()}
	}

	database.DB.Preload("Guest").Preload("MainRole").First(&episodeGuest, episodeGuest.ID)
	return WSResponse{Type: "episode:update_guest_order", Success: true, Data: episodeGuest}
}

// ========== Get Current Episode Assignments ==========

func handleGetCurrentEpisodeAssignments(_ json.RawMessage) WSResponse {
	// Znajdź aktualny odcinek
	var currentEpisode models.Episode
	if err := database.DB.Where("is_current = ?", true).
		Preload("Season").
		Preload("EpisodeStaff.Staff").
		Preload("EpisodeStaff.MainRole").
		Preload("EpisodeGuests.Guest").
		Preload("EpisodeGuests.MainRole").
		First(&currentEpisode).Error; err != nil {
		return WSResponse{Type: "episode:get_current_assignments", Success: false, Error: "No current episode found"}
	}

	return WSResponse{Type: "episode:get_current_assignments", Success: true, Data: currentEpisode}
}
