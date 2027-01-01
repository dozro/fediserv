// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package MediaDb

import (
	mediaTypes "git.gay/gofedi/fediserv/packages/types/media"
	simplesTypes "git.gay/gofedi/fediserv/packages/types/simples"
	"gorm.io/gorm"
)

func CreateRemoteMedia(db *gorm.DB, mr *mediaTypes.MediaRecord) (*mediaTypes.MediaRecord, error) {
	mr.MediaID = simplesTypes.NewFileId()
	t := db.Create(&mr)
	if t.Error != nil {
		return nil, t.Error
	}
	return mr, nil
}
