package handlers

import (
	"encoding/json"
	"fmt"
	"recorder-server/database"
	"recorder-server/models"
)

func handleCameraSwitch(data json.RawMessage) WSResponse {
	var req struct {
		CameraName     string `json:"cameraName"`
		ActivePreset   string `json:"activePreset"`   // "ultra", "high", "medium", "low"
		InactivePreset string `json:"inactivePreset"` // "low", "minimal"
		SceneName      string `json:"sceneName"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "sequence:camera_switch", Success: false, Error: err.Error()}
	}

	// Domyślne wartości
	if req.ActivePreset == "" {
		req.ActivePreset = "high"
	}
	if req.InactivePreset == "" {
		req.InactivePreset = "low"
	}
	if req.SceneName == "" {
		req.SceneName = "KAMERY"
	}

	// Generuj sekwencję
	actions := GenerateCameraSwitchSequence(
		req.CameraName,
		req.ActivePreset,
		req.InactivePreset,
		req.SceneName,
	)

	// Wykonaj asynchronicznie
	go func() {
		if err := ExecuteSequence(actions); err != nil {
			SendBroadcast("sequence:error", map[string]string{
				"error": err.Error(),
			}, "all")
		} else {
			SendBroadcast("sequence:completed", map[string]string{
				"sequence": "camera_switch",
				"camera":   req.CameraName,
			}, "all")
		}
	}()

	return WSResponse{
		Type:    "sequence:camera_switch",
		Success: true,
		Data:    map[string]interface{}{"actions": len(actions), "executing": true},
	}
}

func handleStartRecording(_ json.RawMessage) WSResponse {
	actions := GenerateRecordingStartSequence()

	go func() {
		if err := ExecuteSequence(actions); err != nil {
			SendBroadcast("sequence:error", map[string]string{"error": err.Error()}, "all")
		} else {
			SendBroadcast("sequence:completed", map[string]string{"sequence": "start_recording"}, "all")
		}
	}()

	return WSResponse{Type: "sequence:start_recording", Success: true, Data: map[string]interface{}{"executing": true}}
}

func handleStopRecording(_ json.RawMessage) WSResponse {
	actions := GenerateRecordingStopSequence()

	go func() {
		if err := ExecuteSequence(actions); err != nil {
			SendBroadcast("sequence:error", map[string]string{"error": err.Error()}, "all")
		} else {
			SendBroadcast("sequence:completed", map[string]string{"sequence": "stop_recording"}, "all")
		}
	}()

	return WSResponse{Type: "sequence:stop_recording", Success: true, Data: map[string]interface{}{"executing": true}}
}

func handlePlayVideoWithAudio(data json.RawMessage) WSResponse {
	var req struct {
		VideoID uint `json:"videoId"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "sequence:play_video_audio", Success: false, Error: err.Error()}
	}

	// Pobierz video z bazy
	var video models.Video
	if err := database.DB.First(&video, req.VideoID).Error; err != nil {
		return WSResponse{Type: "sequence:play_video_audio", Success: false, Error: "Video not found"}
	}

	// Generuj sekwencję
	actions := GeneratePlayVideoWithAudioSequence(&video, video.Duration)

	// Wykonaj asynchronicznie
	go func() {
		if err := ExecuteSequence(actions); err != nil {
			SendBroadcast("sequence:error", map[string]string{
				"error": err.Error(),
			}, "all")
		} else {
			SendBroadcast("sequence:completed", map[string]string{
				"sequence": "play_video_audio",
				"videoId":  fmt.Sprintf("%d", video.ID),
			}, "all")
		}
	}()

	return WSResponse{
		Type:    "sequence:play_video_audio",
		Success: true,
		Data:    map[string]interface{}{"actions": len(actions), "executing": true},
	}
}

func handlePlayVideoWithMics(data json.RawMessage) WSResponse {
	var req struct {
		VideoID uint `json:"videoId"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "sequence:play_video_mics", Success: false, Error: err.Error()}
	}

	// Pobierz video z bazy
	var video models.Video
	if err := database.DB.First(&video, req.VideoID).Error; err != nil {
		return WSResponse{Type: "sequence:play_video_mics", Success: false, Error: "Video not found"}
	}

	// Generuj sekwencję
	actions := GeneratePlayVideoWithMicsSequence(&video, video.Duration)

	// Wykonaj asynchronicznie
	go func() {
		if err := ExecuteSequence(actions); err != nil {
			SendBroadcast("sequence:error", map[string]string{
				"error": err.Error(),
			}, "all")
		} else {
			SendBroadcast("sequence:completed", map[string]string{
				"sequence": "play_video_mics",
				"videoId":  fmt.Sprintf("%d", video.ID),
			}, "all")
		}
	}()

	return WSResponse{
		Type:    "sequence:play_video_mics",
		Success: true,
		Data:    map[string]interface{}{"actions": len(actions), "executing": true},
	}
}
