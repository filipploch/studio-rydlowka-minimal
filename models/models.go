package models

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"time"
)

// IntSlice - helper do przechowywania array intów w SQLite jako JSON
type IntSlice []uint

func (s IntSlice) Value() (driver.Value, error) {
	return json.Marshal(s)
}

func (s *IntSlice) Scan(value interface{}) error {
	if value == nil {
		*s = IntSlice{}
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return errors.New("failed to unmarshal IntSlice")
	}
	return json.Unmarshal(bytes, s)
}

// Season - sezon
type Season struct {
	ID        uint   `gorm:"primaryKey"`
	Number    int    `gorm:"uniqueIndex;not null"`
	Name      string `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Episodes []Episode `gorm:"foreignKey:SeasonID"`
}

// Episode - odcinek
type Episode struct {
	ID        uint      `gorm:"primaryKey"`
	Number    int       `gorm:"uniqueIndex;not null"`
	SeasonID  uint      `gorm:"not null"`
	Date      time.Time `gorm:"not null"`
	IsCurrent bool      `gorm:"default:false"`
	Title     string    `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time

	Season        Season         `gorm:"foreignKey:SeasonID"`
	EpisodeStaff  []EpisodeStaff `gorm:"foreignKey:EpisodeID"`
	EpisodeGuests []EpisodeGuest `gorm:"foreignKey:EpisodeID"`
}

// Staff - stali członkowie ekipy
type Staff struct {
	ID        uint   `gorm:"primaryKey"`
	FirstName string `gorm:"not null"`
	Nick      string
	LastName  string `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time

	EpisodeStaff []EpisodeStaff `gorm:"foreignKey:StaffID"`
}

// Guest - goście programu
type Guest struct {
	ID        uint   `gorm:"primaryKey"`
	FirstName string `gorm:"not null"`
	Nick      string
	LastName  string `gorm:"not null"`
	CreatedAt time.Time
	UpdatedAt time.Time

	EpisodeGuests []EpisodeGuest `gorm:"foreignKey:GuestID"`
}

// StaffType - typy ról członków ekipy
type StaffType struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"uniqueIndex;not null"`
}

// GuestType - typy ról gości
type GuestType struct {
	ID   uint   `gorm:"primaryKey"`
	Name string `gorm:"uniqueIndex;not null"`
}

type Video struct {
	ID             uint   `gorm:"primaryKey"`
	EpisodeID      uint   `gorm:"not null;index"` // Bezpośrednie powiązanie
	FileName       string `gorm:"not null"`
	PathToFile     string `gorm:"not null"`
	Title          string
	Subtitle       string
	Duration       int      `gorm:"not null"` // ms - auto z ffprobe
	Authors        IntSlice `gorm:"type:json"`
	FileSize       int64    `gorm:"not null"` // auto
	FileChecksum   string   `gorm:"not null"` // auto - SHA256
	OrderInEpisode int      `gorm:"not null;default:0"`
	IsVerified     bool     `gorm:"default:false"`
	CreatedAt      time.Time
	UpdatedAt      time.Time

	Episode Episode `gorm:"foreignKey:EpisodeID"` // Tylko to potrzebne
}

// EpisodeStaff - relacja odcinek-członek ekipy
type EpisodeStaff struct {
	ID         uint     `gorm:"primaryKey"`
	EpisodeID  uint     `gorm:"not null;uniqueIndex:idx_episode_staff"`
	StaffID    uint     `gorm:"not null;uniqueIndex:idx_episode_staff"`
	Roles      IntSlice `gorm:"type:json;not null"` // array staffTypeIds
	MainRoleID uint     `gorm:"not null"`
	Order      int      `gorm:"not null"` // pozycja przy stole
	OrderInUI  int      `gorm:"not null"` // kolejność wyświetlania

	Episode  Episode   `gorm:"foreignKey:EpisodeID"`
	Staff    Staff     `gorm:"foreignKey:StaffID"`
	MainRole StaffType `gorm:"foreignKey:MainRoleID"`
}

// EpisodeGuest - relacja odcinek-gość
type EpisodeGuest struct {
	ID         uint     `gorm:"primaryKey"`
	EpisodeID  uint     `gorm:"not null;uniqueIndex:idx_episode_guest"`
	GuestID    uint     `gorm:"not null;uniqueIndex:idx_episode_guest"`
	Roles      IntSlice `gorm:"type:json;not null"` // array guestTypeIds
	MainRoleID uint     `gorm:"not null"`
	Order      int      `gorm:"not null"` // pozycja przy stole
	OrderInUI  int      `gorm:"not null"` // kolejność wyświetlania

	Episode  Episode   `gorm:"foreignKey:EpisodeID"`
	Guest    Guest     `gorm:"foreignKey:GuestID"`
	MainRole GuestType `gorm:"foreignKey:MainRoleID"`
}
