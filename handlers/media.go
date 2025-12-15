package handlers

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"

	"recorder-server/models"
)

const MediaRootDir = "./media/episodes/video"

// CreateEpisodeMediaFolder - tworzy folder dla odcinka
func CreateEpisodeMediaFolder(episodeNumber int) error {
	folderPath := filepath.Join(MediaRootDir, strconv.Itoa(episodeNumber))

	if err := os.MkdirAll(folderPath, 0755); err != nil {
		return err
	}

	log.Printf("Created media folder for episode %d: %s", episodeNumber, folderPath)
	return nil
}

// ScanEpisodeVideos - skanuje folder odcinka i zwraca listę plików
// func ScanEpisodeVideos(episodeNumber int) ([]VideoFileInfo, error) {
// 	folderPath := filepath.Join(MediaRootDir, strconv.Itoa(episodeNumber))

// 	// Utwórz folder jeśli nie istnieje
// 	if _, err := os.Stat(folderPath); os.IsNotExist(err) {
// 		if err := CreateEpisodeMediaFolder(episodeNumber); err != nil {
// 			return nil, err
// 		}
// 	}

// 	files, err := os.ReadDir(folderPath)
// 	if err != nil {
// 		return nil, err
// 	}

// 	var videoFiles []VideoFileInfo
// 	videoExtensions := map[string]bool{
// 		".mp4": true, ".avi": true, ".mov": true,
// 		".mkv": true, ".wmv": true, ".flv": true,
// 	}

// 	for _, file := range files {
// 		if file.IsDir() {
// 			continue
// 		}

// 		ext := strings.ToLower(filepath.Ext(file.Name()))
// 		if !videoExtensions[ext] {
// 			continue
// 		}

// 		filePath := filepath.Join(folderPath, file.Name())
// 		fileInfo, err := os.Stat(filePath)
// 		if err != nil {
// 			continue
// 		}

// 		videoFiles = append(videoFiles, VideoFileInfo{
// 			FileName: file.Name(),
// 			FilePath: filePath,
// 			FileSize: fileInfo.Size(),
// 			IsInDB:   false, // Sprawdzimy to za chwilę
// 			IsValid:  true,
// 		})
// 	}

// 	return videoFiles, nil
// }

func ScanEpisodeVideos(episodeNumber int) ([]VideoFileInfo, error) {
	folderPath := filepath.Join(MediaRootDir, strconv.Itoa(episodeNumber))

	// Utwórz folder jeśli nie istnieje
	if _, err := os.Stat(folderPath); os.IsNotExist(err) {
		if err := CreateEpisodeMediaFolder(episodeNumber); err != nil {
			return nil, err
		}
	}

	files, err := os.ReadDir(folderPath)
	if err != nil {
		return nil, err
	}

	var videoFiles []VideoFileInfo
	videoExtensions := map[string]bool{
		".mp4": true, ".avi": true, ".mov": true,
		".mkv": true, ".wmv": true, ".flv": true,
	}

	for _, file := range files {
		if file.IsDir() {
			continue
		}

		ext := strings.ToLower(filepath.Ext(file.Name()))
		if !videoExtensions[ext] {
			continue
		}

		// Ścieżka względna
		filePath := filepath.Join(folderPath, file.Name())

		// Normalizuj do bezwzględnej
		normalizedPath, err := NormalizeFilePath(filePath)
		if err != nil {
			log.Printf("Failed to normalize path for %s: %v", file.Name(), err)
			continue
		}

		fileInfo, err := os.Stat(filePath)
		if err != nil {
			continue
		}

		videoFiles = append(videoFiles, VideoFileInfo{
			FileName: file.Name(),
			FilePath: normalizedPath, // TUTAJ znormalizowana ścieżka!
			FileSize: fileInfo.Size(),
			IsInDB:   false, // Sprawdzimy to za chwilę
			IsValid:  true,
		})
	}

	return videoFiles, nil
}

type VideoFileInfo struct {
	FileName       string `json:"fileName"`
	FilePath       string `json:"filePath"`
	FileSize       int64  `json:"fileSize"`
	IsInDB         bool   `json:"isInDB"`
	IsValid        bool   `json:"isValid"`
	VideoID        uint   `json:"videoId,omitempty"`
	Title          string `json:"title,omitempty"`
	Duration       int    `json:"duration,omitempty"`
	OrderInEpisode int    `json:"orderInEpisode,omitempty"`
}

// CalculateFileChecksum - oblicza SHA256 hash pliku
func CalculateFileChecksum(filePath string) (string, error) {
	file, err := os.Open(filePath)
	if err != nil {
		return "", err
	}
	defer file.Close()

	hash := sha256.New()
	if _, err := io.Copy(hash, file); err != nil {
		return "", err
	}

	return hex.EncodeToString(hash.Sum(nil)), nil
}

// GetVideoDuration - pobiera długość filmu w milisekundach używając ffprobe
func GetVideoDuration(filePath string) (int, error) {
	cmd := exec.Command("ffprobe",
		"-v", "error",
		"-show_entries", "format=duration",
		"-of", "default=noprint_wrappers=1:nokey=1",
		filePath,
	)

	output, err := cmd.Output()
	if err != nil {
		return 0, fmt.Errorf("ffprobe error: %v", err)
	}

	durationStr := strings.TrimSpace(string(output))
	durationSec, err := strconv.ParseFloat(durationStr, 64)
	if err != nil {
		return 0, err
	}

	// Konwersja na milisekundy
	return int(durationSec * 1000), nil
}

// VerifyVideoFile - sprawdza czy plik nie został podmieniony
func VerifyVideoFile(video *models.Video) (bool, error) {
	// Sprawdź czy plik istnieje
	fileInfo, err := os.Stat(video.PathToFile)
	if err != nil {
		return false, err
	}

	// Sprawdź rozmiar
	if fileInfo.Size() != video.FileSize {
		return false, nil
	}

	// Sprawdź checksum
	currentChecksum, err := CalculateFileChecksum(video.PathToFile)
	if err != nil {
		return false, err
	}

	return currentChecksum == video.FileChecksum, nil
}

// NormalizeFilePath - konwertuje ścieżkę na bezwzględną z / (dla OBS)
func NormalizeFilePath(filePath string) (string, error) {
	// Konwertuj na absolutną ścieżkę
	absPath, err := filepath.Abs(filePath)
	if err != nil {
		return "", err
	}

	// Zamień \ na / (OBS wymaga forward slashes)
	normalizedPath := filepath.ToSlash(absPath)

	return normalizedPath, nil
}
