// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package mediaTypes

import (
	"time"

	simplesTypes "git.gay/gofedi/fediserv/packages/types/simples"
	"gorm.io/datatypes"
)

type MediaRecord struct {
	MediaID     simplesTypes.Id `gorm:"primaryKey" db:"media_id"`
	Kind        FileKind        `gorm:"index;not null"`
	Name        string          `gorm:"not null"`
	ContentType string          `gorm:"not null"`
	SizeBytes   int64           `gorm:"not null"`
	SHA256      string          `gorm:"index"`
	Location    datatypes.JSON  `gorm:"type:jsonb;not null"`
	CreatedAt   time.Time       `gorm:"autoCreateTime;not null"`
	UpdatedAt   time.Time       `gorm:"autoUpdateTime"`
}
