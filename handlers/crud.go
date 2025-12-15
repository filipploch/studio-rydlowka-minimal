package handlers

import (
	"encoding/json"
)

type WSMessage struct {
	Type string          `json:"type"`
	Data json.RawMessage `json:"data"`
}

type WSResponse struct {
	Type    string      `json:"type"`
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
}

type IDRequest struct {
	ID uint `json:"id"`
}

func HandleCRUDMessage(msg WSMessage) WSResponse {
	switch msg.Type {
	// Season
	case "season:create":
		return createSeason(msg.Data)
	case "season:list":
		return listSeasons()
	case "season:get":
		return getSeason(msg.Data)
	case "season:update":
		return updateSeason(msg.Data)
	case "season:delete":
		return deleteSeason(msg.Data)

	// Episode
	case "episode:create":
		return createEpisode(msg.Data)
	case "episode:list":
		return listEpisodes()
	case "episode:get":
		return getEpisode(msg.Data)
	case "episode:update":
		return updateEpisode(msg.Data)
	case "episode:delete":
		return deleteEpisode(msg.Data)
	case "episode:set_current":
		return setCurrentEpisode(msg.Data)

	case "episode:scan_videos":
		return handleScanEpisodeVideos(msg.Data)
	case "episode:add_video":
		return handleAddVideoToEpisode(msg.Data)

	// Staff
	case "staff:create":
		return createStaff(msg.Data)
	case "staff:list":
		return listStaff()
	case "staff:get":
		return getStaff(msg.Data)
	case "staff:update":
		return updateStaff(msg.Data)
	case "staff:delete":
		return deleteStaff(msg.Data)

	// StaffType
	case "stafftype:create":
		return createStaffType(msg.Data)
	case "stafftype:list":
		return listStaffTypes()
	case "stafftype:delete":
		return deleteStaffType(msg.Data)

	// Guest
	case "guest:create":
		return createGuest(msg.Data)
	case "guest:list":
		return listGuests()
	case "guest:get":
		return getGuest(msg.Data)
	case "guest:update":
		return updateGuest(msg.Data)
	case "guest:delete":
		return deleteGuest(msg.Data)

	// GuestType
	case "guesttype:create":
		return createGuestType(msg.Data)
	case "guesttype:list":
		return listGuestTypes()
	case "guesttype:delete":
		return deleteGuestType(msg.Data)

	// EpisodeStaff
	case "episodestaff:create":
		return createEpisodeStaff(msg.Data)
	case "episodestaff:list":
		return listEpisodeStaff(msg.Data)
	case "episodestaff:update":
		return updateEpisodeStaff(msg.Data)
	case "episodestaff:delete":
		return deleteEpisodeStaff(msg.Data)

	// EpisodeGuest
	case "episodeguest:create":
		return createEpisodeGuest(msg.Data)
	case "episodeguest:list":
		return listEpisodeGuests(msg.Data)
	case "episodeguest:update":
		return updateEpisodeGuest(msg.Data)
	case "episodeguest:delete":
		return deleteEpisodeGuest(msg.Data)

	// OBS
	case "obs:connect":
		return handleOBSConnect(msg.Data)
	case "obs:disconnect":
		return handleOBSDisconnect(msg.Data)
	case "obs:status":
		return handleOBSStatus(msg.Data)
	case "obs:request":
		return handleOBSRequest(msg.Data)
	case "obs:get_scenes":
		return handleOBSGetScenes(msg.Data)
	case "obs:get_sources":
		return handleOBSGetSources(msg.Data)
	case "obs:start_recording":
		return handleOBSStartRecording(msg.Data)
	case "obs:stop_recording":
		return handleOBSStopRecording(msg.Data)
	case "obs:set_scene":
		return handleOBSSetScene(msg.Data)
	case "obs:set_mute":
		return handleOBSSetMute(msg.Data)
	case "obs:set_media_source":
		return handleOBSSetMediaSource(msg.Data)
	case "sequence:camera_switch":
		return handleCameraSwitch(msg.Data)
	case "sequence:start_recording":
		return handleStartRecording(msg.Data)
	case "sequence:stop_recording":
		return handleStopRecording(msg.Data)
	case "obs:set_source_filter_enabled":
		return handleOBSSetSourceFilterEnabled(msg.Data)
	case "obs:set_scene_item_enabled":
		return handleOBSSetSceneItemEnabled(msg.Data)
	case "episode:assign_staff":
		return handleAssignStaffToCurrentEpisode(msg.Data)
	case "episode:unassign_staff":
		return handleUnassignStaffFromCurrentEpisode(msg.Data)
	case "episode:update_staff_order":
		return handleUpdateStaffOrder(msg.Data)
	case "episode:assign_guest":
		return handleAssignGuestToCurrentEpisode(msg.Data)
	case "episode:unassign_guest":
		return handleUnassignGuestFromCurrentEpisode(msg.Data)
	case "episode:update_guest_order":
		return handleUpdateGuestOrder(msg.Data)
	case "episode:get_current_assignments":
		return handleGetCurrentEpisodeAssignments(msg.Data)
	case "obs:get_scene_item_enabled":
		return handleOBSGetSceneItemEnabled(msg.Data)
	case "obs:set_input_volume":
		return handleOBSSetInputVolume(msg.Data)
	case "obs:get_input_volume":
		return handleOBSGetInputVolume(msg.Data)
	case "obs:get_media_source_file":
		return handleOBSGetMediaSourceFile(msg.Data)
	case "obs:clear_media_source":
		return handleOBSClearMediaSource(msg.Data)
	case "sequence:play_video_audio":
		return handlePlayVideoWithAudio(msg.Data)
	case "sequence:play_video_mics":
		return handlePlayVideoWithMics(msg.Data)

	default:
		return WSResponse{
			Type:    msg.Type,
			Success: false,
			Error:   "Unknown message type",
		}
	}
}
