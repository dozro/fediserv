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

func GetMediaRecordById(db *gorm.DB, id simplesTypes.FileId) (*mediaTypes.MediaRecord, error) {
	var mediaRecord mediaTypes.MediaRecord
	result := db.Model(&mediaTypes.MediaRecord{}).Where("media_id = ?", id).First(&mediaRecord)
	if result.Error != nil {
		return nil, result.Error
	}
	return &mediaRecord, nil
}
