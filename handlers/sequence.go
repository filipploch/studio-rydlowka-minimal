package handlers

import (
	"fmt"
	"log"
	"recorder-server/models"
	"time"
)

// CameraPreset - preset jakości kamery
type CameraPreset struct {
	Name       string
	Buffering  int
	HWDecode   bool
	Resolution string
	ResType    int
}

// Predefiniowane presety jakości
var QualityPresets = map[string]CameraPreset{
	"ultra": {
		Name:       "Ultra Quality",
		Buffering:  1,
		HWDecode:   false,
		Resolution: "1920x1080",
		ResType:    1,
	},
	"high": {
		Name:       "High Quality",
		Buffering:  2,
		HWDecode:   false,
		Resolution: "1920x1080",
		ResType:    1,
	},
	"medium": {
		Name:       "Medium Quality",
		Buffering:  3,
		HWDecode:   true,
		Resolution: "1280x720",
		ResType:    1,
	},
	"low": {
		Name:       "Low Quality (Standby)",
		Buffering:  5,
		HWDecode:   true,
		Resolution: "640x480",
		ResType:    0,
	},
	"minimal": {
		Name:       "Minimal (Background)",
		Buffering:  10,
		HWDecode:   true,
		Resolution: "320x240",
		ResType:    0,
	},
}

// CameraConfig - konfiguracja kamery w systemie
type CameraConfig struct {
	Name        string // Nazwa w OBS, np. "Camera 1 - HDMI Capture"
	SceneItemID int    // ID elementu sceny w OBS
}

// SystemCameras - globalna konfiguracja kamer (możesz to później przenieść do DB lub JSON)
var SystemCameras = []CameraConfig{
	{Name: "Kamera1", SceneItemID: 3},
	{Name: "Kamera2", SceneItemID: 4},
	{Name: "Kamera3", SceneItemID: 6},
	{Name: "Kamera4", SceneItemID: 7},
} // TODO getSceneItemId(SceneName, sourceName)

// SequenceAction - pojedyncza akcja w sekwencji
type SequenceAction struct {
	Order      int
	Target     string                 // "obs", "esp32", "delay"
	Command    map[string]interface{} // Komenda do wykonania
	DelayAfter int                    // Opóźnienie po akcji (ms)
}

// GenerateCameraSwitchSequence - generuje sekwencję przełączenia kamery
func GenerateCameraSwitchSequence(
	activeCameraName string,
	activePreset string,
	inactivePreset string,
	sceneName string,
) []SequenceAction {

	actions := []SequenceAction{}
	order := 1

	activeQuality := QualityPresets[activePreset]
	inactiveQuality := QualityPresets[inactivePreset]

	log.Printf("Generating camera switch sequence: %s -> %s quality, others -> %s quality",
		activeCameraName, activePreset, inactivePreset)

	// 1. FAZA: Ustaw ustawienia jakości dla wszystkich kamer
	for _, camera := range SystemCameras {
		var preset CameraPreset
		if camera.Name == activeCameraName {
			preset = activeQuality
		} else {
			preset = inactiveQuality
		}

		actions = append(actions, SequenceAction{
			Order:  order,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "SetInputSettings",
				"inputName":   camera.Name,
				"inputSettings": map[string]interface{}{
					"buffering":  preset.Buffering,
					"hw_decode":  preset.HWDecode,
					"res_type":   preset.ResType,
					"resolution": preset.Resolution,
				},
			},
			DelayAfter: 50, // Krótkie opóźnienie między kamerami
		})
		order++
	}

	// 2. FAZA: Pokaż aktywną kamerę, ukryj pozostałe
	for _, camera := range SystemCameras {
		enabled := camera.Name == activeCameraName

		actions = append(actions, SequenceAction{
			Order:  order,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType":      "SetSceneItemEnabled",
				"sceneName":        sceneName,
				"sceneItemId":      camera.SceneItemID,
				"sceneItemEnabled": enabled,
			},
			DelayAfter: 0,
		})
		order++
	}

	log.Printf("Generated %d actions for camera switch", len(actions))
	return actions
}

// ExecuteSequence - wykonaj sekwencję akcji
func ExecuteSequence(actions []SequenceAction) error {
	if !IsOBSConnected() {
		return fmt.Errorf("OBS not connected")
	}

	log.Printf("Executing sequence with %d actions...", len(actions))

	for _, action := range actions {
		log.Printf("Action %d/%d: %s -> %v",
			action.Order, len(actions), action.Target, action.Command["requestType"])

		switch action.Target {
		case "obs":
			// Wyciągnij requestType i requestData
			requestType, ok := action.Command["requestType"].(string)
			if !ok {
				log.Printf("Invalid requestType in action %d", action.Order)
				continue
			}

			// Przygotuj requestData (wszystko poza requestType)
			requestData := make(map[string]interface{})
			for key, value := range action.Command {
				if key != "requestType" {
					requestData[key] = value
				}
			}

			// Wyślij request do OBS
			_, err := SendOBSRequest(requestType, requestData)
			if err != nil {
				log.Printf("Action %d failed: %v", action.Order, err)
				// Kontynuuj mimo błędu
			}

		case "overlay":
			// Wyślij do overlay clients
			actionType, ok := action.Command["action"].(string)
			if !ok {
				log.Printf("Invalid action in overlay command")
				continue
			}

			// Usuń "action" z Command, resztę wyślij jako data
			overlayData := make(map[string]interface{})
			for key, value := range action.Command {
				if key != "action" {
					overlayData[key] = value
				}
			}

			// Jeśli overlayData jest puste, wyślij nil
			var dataToSend interface{} = overlayData
			if len(overlayData) == 0 {
				dataToSend = nil
			}

			BroadcastToClients("overlay:"+actionType, dataToSend, "overlay")

			log.Printf("Sent overlay signal: overlay:%s with data: %v", actionType, dataToSend)

		case "timer":
			// Uruchom timer w osobnym wątku
			actionType, ok := action.Command["action"].(string)
			if !ok {
				log.Printf("Invalid action in timer command")
				continue
			}

			if actionType == "start_video_timer" {
				duration, _ := action.Command["duration"].(int)
				videoId, _ := action.Command["videoId"].(uint)
				videoTitle, _ := action.Command["videoTitle"].(string)

				go StartVideoTimer(duration, videoId, videoTitle)
			}

		case "esp32":
			// TODO: Implementacja wysyłania do ESP32
			log.Printf("ESP32 command: %v (not implemented yet)", action.Command)

		case "delay":
			// Specjalne opóźnienie (jeśli potrzebne)
			if delayMs, ok := action.Command["ms"].(int); ok {
				time.Sleep(time.Duration(delayMs) * time.Millisecond)
			}
		}

		// Opóźnienie po akcji
		if action.DelayAfter > 0 {
			time.Sleep(time.Duration(action.DelayAfter) * time.Millisecond)
		}
	}

	log.Println("Sequence execution completed")
	return nil
}

// GenerateRecordingStartSequence - sekwencja startu nagrywania
func GenerateRecordingStartSequence() []SequenceAction {
	return []SequenceAction{
		{
			Order:  1,
			Target: "esp32",
			Command: map[string]interface{}{
				"action": "set_light",
				"value":  100,
			},
			DelayAfter: 500,
		},
		{
			Order:  2,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "StartRecord",
			},
			DelayAfter: 0,
		},
	}
}

// GenerateRecordingStopSequence - sekwencja zatrzymania nagrywania
func GenerateRecordingStopSequence() []SequenceAction {
	return []SequenceAction{
		{
			Order:  1,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "StopRecord",
			},
			DelayAfter: 1000,
		},
		{
			Order:  2,
			Target: "esp32",
			Command: map[string]interface{}{
				"action": "set_light",
				"value":  0,
			},
			DelayAfter: 0,
		},
	}
}

// StartVideoTimer - odlicza czas filmu i automatycznie wraca do kamery
func StartVideoTimer(durationMs int, videoId uint, videoTitle string) {
	log.Printf("Video timer started: %s (%d ms)", videoTitle, durationMs)

	// Broadcast info o rozpoczęciu
	BroadcastToClients("video:timer_started", map[string]interface{}{
		"videoId":    videoId,
		"videoTitle": videoTitle,
		"duration":   durationMs,
	}, "all")

	// Odliczaj do 3 sekundy przed końcem
	timeBeforeEnd := 500 // 3 sekundy przed końcem
	waitTime := durationMs - timeBeforeEnd

	if waitTime > 0 {
		time.Sleep(time.Duration(waitTime) * time.Millisecond)
	}

	log.Printf("Video ending soon, preparing transition back to camera...")

	// Wygeneruj sekwencję powrotu do kamery
	returnSequence := GenerateReturnToCameraSequence("Camera 2 - HDMI Capture") // TODO: Zapamiętaj aktywną kamerę

	// Wykonaj sekwencję powrotu
	if err := ExecuteSequence(returnSequence); err != nil {
		log.Printf("Error executing return sequence: %v", err)
	}

	// Broadcast info o zakończeniu
	BroadcastToClients("video:timer_completed", map[string]interface{}{
		"videoId":    videoId,
		"videoTitle": videoTitle,
	}, "all")

	log.Printf("Video timer completed: %s", videoTitle)
}

// GeneratePlayVideoWithAudioSequence - odtwarzanie video z dźwiękiem (wycisz mikrofony)
func GeneratePlayVideoWithAudioSequence(videoFile *models.Video, videoDurationMs int) []SequenceAction {
	actions := []SequenceAction{
		// 1. Wyślij sygnał do overlay - pokaż transition
		{
			Order:  1,
			Target: "overlay",
			Command: map[string]interface{}{
				"action": "show_transition",
				"text":   "",
			},
			DelayAfter: 600,
		},
		// 2. Wycisz wszystkie mikrofony
		{
			Order:  2,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "SetInputMute",
				"inputName":   "Mikrofon1",
				"inputMuted":  true,
			},
			DelayAfter: 0,
		},
		{
			Order:  3,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "SetInputMute",
				"inputName":   "Mikrofon2",
				"inputMuted":  true,
			},
			DelayAfter: 0,
		},
		{
			Order:  4,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "SetInputMute",
				"inputName":   "Mikrofon3",
				"inputMuted":  true,
			},
			DelayAfter: 0,
		},
		{
			Order:  5,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "SetInputMute",
				"inputName":   "Mikrofon4",
				"inputMuted":  true,
			},
			DelayAfter: 0,
		},
		{
			Order:  6,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "SetInputMute",
				"inputName":   "Mikrofon5",
				"inputMuted":  true,
			},
			DelayAfter: 0,
		},
		{
			Order:  7,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType":      "SetSceneItemEnabled",
				"sceneName":        "VIDEO",
				"sceneItemId":      4,
				"sceneItemEnabled": true,
			},
			DelayAfter: 0,
		},
		// Wycisz źródło Video
		{
			Order:  8,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "SetInputMute",
				"inputName":   "Video",
				"inputMuted":  true,
			},
			DelayAfter: 1000,
		},
		// Ukryj wszystkie kamery w scenie OUTPUT
		{
			Order:  9,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType":      "SetSceneItemEnabled",
				"sceneName":        "KAMERY",
				"sceneItemId":      3,
				"sceneItemEnabled": false,
			},
			DelayAfter: 0,
		},
		{
			Order:  10,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType":      "SetSceneItemEnabled",
				"sceneName":        "KAMERY",
				"sceneItemId":      4,
				"sceneItemEnabled": false,
			},
			DelayAfter: 0,
		},
		{
			Order:  11,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType":      "SetSceneItemEnabled",
				"sceneName":        "KAMERY",
				"sceneItemId":      6,
				"sceneItemEnabled": false,
			},
			DelayAfter: 0,
		},
		// 5. Pokaż źródło Video
		{
			Order:  12,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType":      "SetSceneItemEnabled",
				"sceneName":        "KAMERY",
				"sceneItemId":      7,
				"sceneItemEnabled": false,
			},
			DelayAfter: 0,
		},

		// 7. Uruchom timer (w osobnym wątku)
		{
			Order:  14,
			Target: "timer",
			Command: map[string]interface{}{
				"action":     "start_video_timer",
				"duration":   videoDurationMs,
				"videoId":    videoFile.ID,
				"videoTitle": videoFile.Title,
			},
			DelayAfter: 0,
		},
	}

	return actions
}

// GeneratePlayVideoWithMicsSequence - odtwarzanie video z mikrofonami (wycisz film)
func GeneratePlayVideoWithMicsSequence(videoFile *models.Video, videoDurationMs int) []SequenceAction {
	actions := []SequenceAction{
		// 1. Wyślij sygnał do overlay
		{
			Order:  1,
			Target: "overlay",
			Command: map[string]interface{}{
				"action": "show_transition",
				"text":   "",
			},
			DelayAfter: 0,
		},
		// 2. Wycisz źródło Video
		{
			Order:  2,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "SetInputMute",
				"inputName":   "Video",
				"inputMuted":  true,
			},
			DelayAfter: 1000,
		},
		// 3. Pokaż video
		{
			Order:  3,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType":      "SetSceneItemEnabled",
				"sceneName":        "VIDEO",
				"sceneItemId":      4,
				"sceneItemEnabled": true,
			},
			DelayAfter: 0,
		},
		// ukryj kamery
		{
			Order:  4,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType":      "SetSceneItemEnabled",
				"sceneName":        "KAMERY",
				"sceneItemId":      3,
				"sceneItemEnabled": false,
			},
			DelayAfter: 0,
		},
		{
			Order:  5,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType":      "SetSceneItemEnabled",
				"sceneName":        "KAMERY",
				"sceneItemId":      4,
				"sceneItemEnabled": false,
			},
			DelayAfter: 0,
		},
		{
			Order:  6,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType":      "SetSceneItemEnabled",
				"sceneName":        "KAMERY",
				"sceneItemId":      6,
				"sceneItemEnabled": false,
			},
			DelayAfter: 0,
		},
		// 4. Pokaż Video
		{
			Order:  7,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType":      "SetSceneItemEnabled",
				"sceneName":        "KAMERY",
				"sceneItemId":      7,
				"sceneItemEnabled": false,
			},
			DelayAfter: 0,
		},
		// 6. Uruchom timer
		{
			Order:  9,
			Target: "timer",
			Command: map[string]interface{}{
				"action":     "start_video_timer",
				"duration":   videoDurationMs,
				"videoId":    videoFile.ID,
				"videoTitle": videoFile.Title,
			},
			DelayAfter: 0,
		},
	}

	return actions
}

// GenerateReturnToCameraSequence - powrót do kamery po zakończeniu video
func GenerateReturnToCameraSequence(cameraName string) []SequenceAction {
	actions := []SequenceAction{
		// 1. Wyślij sygnał do overlay - transition
		{
			Order:  1,
			Target: "overlay",
			Command: map[string]interface{}{
				"action": "show_transition",
				"text":   "",
			},
			DelayAfter: 600, // Poczekaj na transition
		},
		// 2. Ukryj Video
		{
			Order:  2,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType":      "SetSceneItemEnabled",
				"sceneName":        "KAMERY",
				"sceneItemId":      1,
				"sceneItemEnabled": true,
			},
			DelayAfter: 0,
		},
		// 3. Pokaż kamerę
		{
			Order:  3,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType":      "SetSceneItemEnabled",
				"sceneName":        "VIDEO",
				"sceneItemId":      4,
				"sceneItemEnabled": false,
			},
			DelayAfter: 0,
		},
		// 4. Odmuć mikrofony (wszystkie)
		{
			Order:  4,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "SetInputMute",
				"inputName":   "Mikrofon1",
				"inputMuted":  false,
			},
			DelayAfter: 50,
		},
		{
			Order:  5,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "SetInputMute",
				"inputName":   "Mikrofon2",
				"inputMuted":  false,
			},
			DelayAfter: 50,
		},
		{
			Order:  6,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "SetInputMute",
				"inputName":   "Mikrofon3",
				"inputMuted":  false,
			},
			DelayAfter: 50,
		},
		{
			Order:  7,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "SetInputMute",
				"inputName":   "Mikrofon4",
				"inputMuted":  false,
			},
			DelayAfter: 50,
		},
		{
			Order:  8,
			Target: "obs",
			Command: map[string]interface{}{
				"requestType": "SetInputMute",
				"inputName":   "Mikrofon5",
				"inputMuted":  true,
			},
			DelayAfter: 0,
		},
	}

	return actions
}
