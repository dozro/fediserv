// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package ProfilesDb

import (
	"git.gay/gofedi/fediserv/packages/types"
	simplesTypes "git.gay/gofedi/fediserv/packages/types/simples"
	"gorm.io/gorm"
)

func CreateNewProfile(db *gorm.DB, pd types.Profile) (*types.Profile, error) {
	pd.ProfileId = types.ProfileId(simplesTypes.NewUUIDId())
	t := db.Create(&pd)
	if t.Error != nil {
		return nil, t.Error
	}
	return &pd, nil
}
