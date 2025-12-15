package handlers

import (
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"recorder-server/database"
	"recorder-server/models"
	"strconv"
)

// Skanuj pliki video w folderze odcinka
func handleScanEpisodeVideos(data json.RawMessage) WSResponse {
	var req struct {
		EpisodeNumber int `json:"episodeNumber"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episode:scan_videos", Success: false, Error: err.Error()}
	}

	// Pobierz pliki z folderu
	files, err := ScanEpisodeVideos(req.EpisodeNumber)
	if err != nil {
		return WSResponse{Type: "episode:scan_videos", Success: false, Error: err.Error()}
	}

	// Sprawdź które pliki są w bazie danych
	var episode models.Episode
	if err := database.DB.Where("number = ?", req.EpisodeNumber).First(&episode).Error; err != nil {
		return WSResponse{Type: "episode:scan_videos", Success: false, Error: "Episode not found"}
	}

	var dbVideos []models.Video
	database.DB.Where("episode_id = ?", episode.ID).Find(&dbVideos)

	// Mapuj pliki z bazy
	dbVideoMap := make(map[string]*models.Video)
	for i := range dbVideos {
		dbVideoMap[dbVideos[i].FileName] = &dbVideos[i]
	}

	// Uzupełnij informacje o plikach
	for i := range files {
		if dbVideo, exists := dbVideoMap[files[i].FileName]; exists {
			files[i].IsInDB = true
			files[i].VideoID = dbVideo.ID
			files[i].Title = dbVideo.Title
			files[i].Duration = dbVideo.Duration
			files[i].OrderInEpisode = dbVideo.OrderInEpisode

			// Weryfikuj plik
			isValid, err := VerifyVideoFile(dbVideo)
			if err != nil {
				log.Printf("Error verifying video %s: %v", dbVideo.FileName, err)
				files[i].IsValid = false
			} else {
				files[i].IsValid = isValid
			}
		}
	}

	return WSResponse{Type: "episode:scan_videos", Success: true, Data: files}
}

// Dodaj plik video do odcinka
// func handleAddVideoToEpisode(data json.RawMessage) WSResponse {
// 	var req struct {
// 		EpisodeNumber  int    `json:"episodeNumber"`
// 		FileName       string `json:"fileName"`
// 		Title          string `json:"title"`
// 		Subtitle       string `json:"subtitle"`
// 		Authors        []uint `json:"authors"`
// 		OrderInEpisode int    `json:"orderInEpisode"`
// 	}

// 	if err := json.Unmarshal(data, &req); err != nil {
// 		return WSResponse{Type: "episode:add_video", Success: false, Error: err.Error()}
// 	}

// 	// Pobierz odcinek
// 	var episode models.Episode
// 	if err := database.DB.Where("number = ?", req.EpisodeNumber).First(&episode).Error; err != nil {
// 		return WSResponse{Type: "episode:add_video", Success: false, Error: "Episode not found"}
// 	}

// 	// Ścieżka do pliku
// 	filePath := MediaRootDir + "/" + strconv.Itoa(req.EpisodeNumber) + "/" + req.FileName

// 	log.Println(filePath)

// 	// Normalizuj do bezwzględnej ścieżki z /
// 	normalizedPath, err := NormalizeFilePath(filePath)
// 	if err != nil {
// 		return WSResponse{Type: "episode:add_video", Success: false, Error: "Failed to normalize path: " + err.Error()}
// 	}

// 	log.Println(normalizedPath)

// 	// Oblicz checksum
// 	checksum, err := CalculateFileChecksum(normalizedPath)
// 	if err != nil {
// 		return WSResponse{Type: "episode:add_video", Success: false, Error: "Failed to calculate checksum: " + err.Error()}
// 	}

// 	// Pobierz długość filmu
// 	duration, err := GetVideoDuration(normalizedPath)
// 	if err != nil {
// 		return WSResponse{Type: "episode:add_video", Success: false, Error: "Failed to get video duration: " + err.Error()}
// 	}

// 	// Pobierz rozmiar pliku
// 	fileInfo, err := os.Stat(normalizedPath)
// 	if err != nil {
// 		return WSResponse{Type: "episode:add_video", Success: false, Error: "File not found"}
// 	}

// 	// Utwórz rekord w bazie
// 	video := models.Video{
// 		EpisodeID:      episode.ID,
// 		FileName:       req.FileName,
// 		PathToFile:     normalizedPath,
// 		Title:          req.Title,
// 		Subtitle:       req.Subtitle,
// 		Duration:       duration,
// 		Authors:        models.IntSlice(req.Authors),
// 		FileSize:       fileInfo.Size(),
// 		FileChecksum:   checksum,
// 		OrderInEpisode: req.OrderInEpisode,
// 		IsVerified:     true,
// 	}

// 	if err := database.DB.Create(&video).Error; err != nil {
// 		return WSResponse{Type: "episode:add_video", Success: false, Error: err.Error()}
// 	}

// 	log.Printf("Added video %s to episode %d (duration: %dms, checksum: %s)",
// 		req.FileName, req.EpisodeNumber, duration, checksum[:16])

// 	return WSResponse{Type: "episode:add_video", Success: true, Data: video}
// }

func handleAddVideoToEpisode(data json.RawMessage) WSResponse {
	var req struct {
		EpisodeNumber  int    `json:"episodeNumber"`
		FileName       string `json:"fileName"`
		Title          string `json:"title"`
		Subtitle       string `json:"subtitle"`
		Authors        []uint `json:"authors"`
		OrderInEpisode int    `json:"orderInEpisode"`
	}

	if err := json.Unmarshal(data, &req); err != nil {
		return WSResponse{Type: "episode:add_video", Success: false, Error: err.Error()}
	}

	// Pobierz odcinek
	var episode models.Episode
	if err := database.DB.Where("number = ?", req.EpisodeNumber).First(&episode).Error; err != nil {
		return WSResponse{Type: "episode:add_video", Success: false, Error: "Episode not found"}
	}

	// Ścieżka względna do pliku
	filePath := filepath.Join(MediaRootDir, strconv.Itoa(req.EpisodeNumber), req.FileName)

	// Normalizuj do bezwzględnej ścieżki z /
	normalizedPath, err := NormalizeFilePath(filePath)
	if err != nil {
		return WSResponse{Type: "episode:add_video", Success: false, Error: "Failed to normalize path: " + err.Error()}
	}

	log.Printf("Original path: %s", filePath)
	log.Printf("Normalized path: %s", normalizedPath)

	// UŻYJ normalizedPath wszędzie poniżej!

	// Oblicz checksum - UŻYJ normalizedPath
	checksum, err := CalculateFileChecksum(normalizedPath)
	if err != nil {
		return WSResponse{Type: "episode:add_video", Success: false, Error: "Failed to calculate checksum: " + err.Error()}
	}

	// Pobierz długość filmu - UŻYJ normalizedPath
	duration, err := GetVideoDuration(normalizedPath)
	if err != nil {
		return WSResponse{Type: "episode:add_video", Success: false, Error: "Failed to get video duration: " + err.Error()}
	}

	// Pobierz rozmiar pliku - UŻYJ normalizedPath
	fileInfo, err := os.Stat(normalizedPath)
	if err != nil {
		return WSResponse{Type: "episode:add_video", Success: false, Error: "File not found"}
	}

	// Utwórz rekord w bazie - ZAPISZ normalizedPath
	video := models.Video{
		EpisodeID:      episode.ID,
		FileName:       req.FileName,
		PathToFile:     normalizedPath, // TUTAJ normalizedPath!
		Title:          req.Title,
		Subtitle:       req.Subtitle,
		Duration:       duration,
		Authors:        models.IntSlice(req.Authors),
		FileSize:       fileInfo.Size(),
		FileChecksum:   checksum,
		OrderInEpisode: req.OrderInEpisode,
		IsVerified:     true,
	}

	if err := database.DB.Create(&video).Error; err != nil {
		return WSResponse{Type: "episode:add_video", Success: false, Error: err.Error()}
	}

	log.Printf("Added video %s to episode %d (duration: %dms, checksum: %s)",
		req.FileName, req.EpisodeNumber, duration, checksum[:16])

	return WSResponse{Type: "episode:add_video", Success: true, Data: video}
}
