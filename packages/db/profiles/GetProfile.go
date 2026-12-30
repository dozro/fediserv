package profiles

import (
	"git.gay/gofedi/fediserv/packages/types"
	"gorm.io/gorm"
)

func GetProfileByUsername(db *gorm.DB, username string) (*types.Profile, error) {
	var profile types.Profile
	result := db.Where("user_name = ?", username).First(&profile)
	if result.Error != nil {
		return nil, result.Error
	}
	return &profile, nil
}

func GetProfileById(db *gorm.DB, id string) (*types.Profile, error) {
	var profile types.Profile
	result := db.Where("id = ?", id).First(&profile)
	if result.Error != nil {
		return nil, result.Error
	}
	return &profile, nil
}
