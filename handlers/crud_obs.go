package handlers

import (
	"encoding/json"
	"log"
)

func handleOBSConnect(data json.RawMessage) WSResponse {
	var req struct {
		Address  string `json:"address"`
		Password string `json:"password"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "obs:connect", Success: false, Error: err.Error()}
	}

	if req.Address == "" {
		req.Address = "ws://localhost:4445"
	}

	err := ConnectToOBS(req.Address, req.Password)
	if err != nil {
		return WSResponse{Type: "obs:connect", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "obs:connect", Success: true, Data: map[string]bool{"connected": true}}
}

func handleOBSDisconnect(_ json.RawMessage) WSResponse {
	DisconnectOBS()
	return WSResponse{Type: "obs:disconnect", Success: true}
}

func handleOBSStatus(_ json.RawMessage) WSResponse {
	return WSResponse{
		Type:    "obs:status",
		Success: true,
		Data:    map[string]bool{"connected": IsOBSConnected()},
	}
}

func handleOBSRequest(data json.RawMessage) WSResponse {
	var req struct {
		RequestType string                 `json:"requestType"`
		RequestData map[string]interface{} `json:"requestData"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "obs:request", Success: false, Error: err.Error()}
	}

	response, err := SendOBSRequest(req.RequestType, req.RequestData)
	if err != nil {
		return WSResponse{Type: "obs:request", Success: false, Error: err.Error()}
	}

	if !response.RequestStatus.Result {
		return WSResponse{
			Type:    "obs:request",
			Success: false,
			Error:   response.RequestStatus.Comment,
		}
	}

	return WSResponse{
		Type:    "obs:request",
		Success: true,
		Data:    response.ResponseData,
	}
}

func handleOBSGetScenes(_ json.RawMessage) WSResponse {
	response, err := SendOBSRequest("GetSceneList", nil)
	if err != nil {
		return WSResponse{Type: "obs:get_scenes", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "obs:get_scenes", Success: true, Data: response.ResponseData}
}

func handleOBSGetSources(data json.RawMessage) WSResponse {
	var req struct {
		SceneName string `json:"sceneName"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "obs:get_sources", Success: false, Error: err.Error()}
	}

	response, err := SendOBSRequest("GetSceneItemList", map[string]interface{}{
		"sceneName": req.SceneName,
	})
	if err != nil {
		return WSResponse{Type: "obs:get_sources", Success: false, Error: err.Error()}
	}

	return WSResponse{Type: "obs:get_sources", Success: true, Data: response.ResponseData}
}

func handleOBSStartRecording(_ json.RawMessage) WSResponse {
	response, err := SendOBSRequest("StartRecord", nil)
	if err != nil {
		return WSResponse{Type: "obs:start_recording", Success: false, Error: err.Error()}
	}

	log.Println("Recording started")
	return WSResponse{Type: "obs:start_recording", Success: true, Data: response.ResponseData}
}

func handleOBSStopRecording(_ json.RawMessage) WSResponse {
	response, err := SendOBSRequest("StopRecord", nil)
	if err != nil {
		return WSResponse{Type: "obs:stop_recording", Success: false, Error: err.Error()}
	}

	log.Println("Recording stopped")
	return WSResponse{Type: "obs:stop_recording", Success: true, Data: response.ResponseData}
}

func handleOBSSetScene(data json.RawMessage) WSResponse {
	var req struct {
		SceneName string `json:"sceneName"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "obs:set_scene", Success: false, Error: err.Error()}
	}

	response, err := SendOBSRequest("SetCurrentProgramScene", map[string]interface{}{
		"sceneName": req.SceneName,
	})
	if err != nil {
		return WSResponse{Type: "obs:set_scene", Success: false, Error: err.Error()}
	}

	log.Printf("Scene changed to: %s", req.SceneName)
	return WSResponse{Type: "obs:set_scene", Success: true, Data: response.ResponseData}
}

func handleOBSSetMute(data json.RawMessage) WSResponse {
	var req struct {
		InputName  string `json:"inputName"`
		InputMuted bool   `json:"inputMuted"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "obs:set_mute", Success: false, Error: err.Error()}
	}

	response, err := SendOBSRequest("SetInputMute", map[string]interface{}{
		"inputName":  req.InputName,
		"inputMuted": req.InputMuted,
	})
	if err != nil {
		return WSResponse{Type: "obs:set_mute", Success: false, Error: err.Error()}
	}

	log.Printf("Input %s muted: %v", req.InputName, req.InputMuted)
	return WSResponse{Type: "obs:set_mute", Success: true, Data: response.ResponseData}
}

func handleOBSSetMediaSource(data json.RawMessage) WSResponse {
	var req struct {
		InputName string `json:"inputName"`
		LocalFile string `json:"localFile"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "obs:set_media_source", Success: false, Error: err.Error()}
	}

	response, err := SendOBSRequest("SetInputSettings", map[string]interface{}{
		"inputName": req.InputName,
		"inputSettings": map[string]interface{}{
			"local_file": req.LocalFile,
		},
	})
	if err != nil {
		return WSResponse{Type: "obs:set_media_source", Success: false, Error: err.Error()}
	}

	log.Printf("Media source %s set to: %s", req.InputName, req.LocalFile)
	return WSResponse{Type: "obs:set_media_source", Success: true, Data: response.ResponseData}
}

func handleOBSSetSceneItemEnabled(data json.RawMessage) WSResponse {
	var req struct {
		SceneName        string `json:"sceneName"`
		SourceName       string `json:"sourceName"`
		SceneItemEnabled bool   `json:"sceneItemEnabled"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "obs:set_scene_item_enabled", Success: false, Error: err.Error()}
	}

	// Najpierw musimy znaleźć sceneItemId dla danego źródła
	// GetSceneItemId
	sceneItemIdResponse, err := SendOBSRequest("GetSceneItemId", map[string]interface{}{
		"sceneName":  req.SceneName,
		"sourceName": req.SourceName,
	})
	if err != nil {
		return WSResponse{Type: "obs:set_scene_item_enabled", Success: false, Error: "Failed to get scene item ID: " + err.Error()}
	}

	sceneItemId, ok := sceneItemIdResponse.ResponseData["sceneItemId"].(float64)
	if !ok {
		return WSResponse{Type: "obs:set_scene_item_enabled", Success: false, Error: "Invalid sceneItemId in response"}
	}

	// Teraz ustaw widoczność
	response, err := SendOBSRequest("SetSceneItemEnabled", map[string]interface{}{
		"sceneName":        req.SceneName,
		"sceneItemId":      int(sceneItemId),
		"sceneItemEnabled": req.SceneItemEnabled,
	})
	if err != nil {
		return WSResponse{Type: "obs:set_scene_item_enabled", Success: false, Error: err.Error()}
	}

	log.Printf("Source %s in scene %s visibility set to: %v", req.SourceName, req.SceneName, req.SceneItemEnabled)
	return WSResponse{Type: "obs:set_scene_item_enabled", Success: true, Data: response.ResponseData}
}

func handleOBSSetSourceFilterEnabled(data json.RawMessage) WSResponse {
	var req struct {
		SourceName    string `json:"sourceName"`
		FilterName    string `json:"filterName"`
		FilterEnabled bool   `json:"filterEnabled"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "obs:set_source_filter_enabled", Success: false, Error: err.Error()}
	}

	response, err := SendOBSRequest("SetSourceFilterEnabled", map[string]interface{}{
		"sourceName":    req.SourceName,
		"filterName":    req.FilterName,
		"filterEnabled": req.FilterEnabled,
	})
	if err != nil {
		return WSResponse{Type: "obs:set_source_filter_enabled", Success: false, Error: err.Error()}
	}

	log.Printf("Filter %s on source %s set to: %v", req.FilterName, req.SourceName, req.FilterEnabled)
	return WSResponse{Type: "obs:set_source_filter_enabled", Success: true, Data: response.ResponseData}
}

func handleOBSGetSceneItemEnabled(data json.RawMessage) WSResponse {
	var req struct {
		SceneName  string `json:"sceneName"`
		SourceName string `json:"sourceName"`
		MicNum     int    `json:"micNum"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "obs:get_scene_item_enabled", Success: false, Error: err.Error()}
	}

	// Pobierz sceneItemId
	sceneItemIdResponse, err := SendOBSRequest("GetSceneItemId", map[string]interface{}{
		"sceneName":  req.SceneName,
		"sourceName": req.SourceName,
	})
	if err != nil {
		return WSResponse{Type: "obs:get_scene_item_enabled", Success: false, Error: err.Error()}
	}

	sceneItemId, ok := sceneItemIdResponse.ResponseData["sceneItemId"].(float64)
	if !ok {
		return WSResponse{Type: "obs:get_scene_item_enabled", Success: false, Error: "Invalid sceneItemId"}
	}

	// Pobierz stan widoczności
	response, err := SendOBSRequest("GetSceneItemEnabled", map[string]interface{}{
		"sceneName":   req.SceneName,
		"sceneItemId": int(sceneItemId),
	})
	if err != nil {
		return WSResponse{Type: "obs:get_scene_item_enabled", Success: false, Error: err.Error()}
	}

	// Dodaj micNum do odpowiedzi
	responseData := response.ResponseData
	responseData["micNum"] = req.MicNum

	return WSResponse{Type: "obs:get_scene_item_enabled", Success: true, Data: responseData}
}

func handleOBSSetInputVolume(data json.RawMessage) WSResponse {
	var req struct {
		InputName     string  `json:"inputName"`
		InputVolumeDb float64 `json:"inputVolumeDb"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "obs:set_input_volume", Success: false, Error: err.Error()}
	}

	response, err := SendOBSRequest("SetInputVolume", map[string]interface{}{
		"inputName":     req.InputName,
		"inputVolumeDb": req.InputVolumeDb,
	})
	if err != nil {
		return WSResponse{Type: "obs:set_input_volume", Success: false, Error: err.Error()}
	}

	log.Printf("Input %s volume set to: %.1f dB", req.InputName, req.InputVolumeDb)
	return WSResponse{Type: "obs:set_input_volume", Success: true, Data: response.ResponseData}
}

func handleOBSGetInputVolume(data json.RawMessage) WSResponse {
	var req struct {
		InputName string `json:"inputName"`
		MicNum    int    `json:"micNum"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "obs:get_input_volume", Success: false, Error: err.Error()}
	}

	response, err := SendOBSRequest("GetInputVolume", map[string]interface{}{
		"inputName": req.InputName,
	})
	if err != nil {
		return WSResponse{Type: "obs:get_input_volume", Success: false, Error: err.Error()}
	}

	// Dodaj micNum do odpowiedzi
	responseData := response.ResponseData
	responseData["micNum"] = req.MicNum

	return WSResponse{Type: "obs:get_input_volume", Success: true, Data: responseData}
}

func handleOBSGetMediaSourceFile(data json.RawMessage) WSResponse {
	var req struct {
		InputName string `json:"inputName"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "obs:get_media_source_file", Success: false, Error: err.Error()}
	}

	response, err := SendOBSRequest("GetInputSettings", map[string]interface{}{
		"inputName": req.InputName,
	})
	if err != nil {
		return WSResponse{Type: "obs:get_media_source_file", Success: false, Error: err.Error()}
	}

	// Wyciągnij local_file z inputSettings
	inputSettings, ok := response.ResponseData["inputSettings"].(map[string]interface{})
	if !ok {
		return WSResponse{Type: "obs:get_media_source_file", Success: false, Error: "Invalid inputSettings"}
	}

	localFile := ""
	if lf, ok := inputSettings["local_file"].(string); ok {
		localFile = lf
	}

	return WSResponse{
		Type:    "obs:get_media_source_file",
		Success: true,
		Data: map[string]string{
			"inputName": req.InputName,
			"localFile": localFile,
		},
	}
}

func handleOBSClearMediaSource(data json.RawMessage) WSResponse {
	var req struct {
		InputName string `json:"inputName"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "obs:clear_media_source", Success: false, Error: err.Error()}
	}

	response, err := SendOBSRequest("SetInputSettings", map[string]interface{}{
		"inputName": req.InputName,
		"inputSettings": map[string]interface{}{
			"local_file": "",
		},
	})
	if err != nil {
		return WSResponse{Type: "obs:clear_media_source", Success: false, Error: err.Error()}
	}

	log.Printf("Cleared media source: %s", req.InputName)
	return WSResponse{Type: "obs:clear_media_source", Success: true, Data: response.ResponseData}
}
