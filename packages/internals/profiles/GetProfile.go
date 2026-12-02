package profiles

import (
	"git.gay/gofedi/fediserv/packages/types"
	"gorm.io/gorm"
)

func GetProfileByUsername(db *gorm.DB, username string) (*types.ProfileData, error) {
	var profile types.ProfileData
	result := db.Where("user_name = ?", username).First(&profile)
	if result.Error != nil {
		return nil, result.Error
	}
	return &profile, nil
}
