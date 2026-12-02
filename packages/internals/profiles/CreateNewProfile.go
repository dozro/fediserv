package profiles

import (
	"git.gay/gofedi/fediserv/packages/types"
	"gorm.io/gorm"
)

func CreateNewProfile(db *gorm.DB, pd types.ProfileData) (*types.ProfileData, error) {
	pd.ProfileId = types.ProfileId(types.NewUUIDId())
	t := db.Create(&pd)
	if t.Error != nil {
		return nil, t.Error
	}
	return &pd, nil
}
