package profiles

import (
	"git.gay/gofedi/fediserv/packages/types"
	"gorm.io/gorm"
)

func CreateNewProfile(db *gorm.DB, pd types.ProfileData) *types.ProfileData {
	pd.ProfileId = types.ProfileId(types.NewUUIDId())
	t := db.Create(&pd)
	if t.Commit().Error != nil {
		panic(t.Commit().Error)
	}
	return &pd
}
