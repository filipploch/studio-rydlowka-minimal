package database

import (
	"log"

	"recorder-server/models"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

var DB *gorm.DB

func InitDB(dbPath string) error {
	var err error
	DB, err = gorm.Open(sqlite.Open(dbPath), &gorm.Config{})
	if err != nil {
		return err
	}

	// Auto-migracja
	err = DB.AutoMigrate(
		&models.Season{},
		&models.Episode{},
		&models.Staff{},
		&models.Guest{},
		&models.StaffType{},
		&models.GuestType{},
		&models.Video{},
		&models.EpisodeStaff{},
		&models.EpisodeGuest{},
	)

	if err != nil {
		return err
	}

	// // Hook: tylko jeden odcinek może być current
	// // ZMIENIONE: używamy AFTER zamiast BEFORE
	// DB.Callback().Create().After("gorm:create").Register("enforce_single_current", enforceOneCurrentAfter)
	DB.Callback().Update().After("gorm:update").Register("enforce_single_current", enforceOneCurrentAfter)

	log.Println("Database initialized successfully")

	// Seed initial data
	return seedInitialData()
}

// Hook - zapewnia że tylko jeden odcinek ma isCurrent=true
func enforceOneCurrentAfter(db *gorm.DB) {
	// Tylko dla operacji Update, nie Create
	if db.Statement.Schema != nil && db.Statement.Schema.Table == "episodes" {
		episode, ok := db.Statement.Dest.(*models.Episode)
		if ok && episode.IsCurrent && episode.ID > 0 {
			// Użyj nowej instancji DB żeby uniknąć konfliktów
			newDB := db.Session(&gorm.Session{NewDB: true})
			newDB.Model(&models.Episode{}).
				Where("id != ?", episode.ID).
				Where("is_current = ?", true).
				Update("is_current", false)
		}
	}
}
