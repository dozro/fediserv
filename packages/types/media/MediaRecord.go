// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package mediaTypes

import (
	"time"

	metaTypes "git.gay/gofedi/fediserv/packages/types/meta"
	simplesTypes "git.gay/gofedi/fediserv/packages/types/simples"
	"gorm.io/datatypes"
)

type MediaRecord struct {
	MediaID        simplesTypes.FileId `gorm:"primaryKey" db:"media_id"`
	Kind           FileKind            `gorm:"index;not null"`
	Name           string              `gorm:"not null"`
	AltText        string
	Attribution    metaTypes.Attribution    `gorm:"embedded;embeddedPrefix:attribution_"`
	ContentLicense metaTypes.ContentLicense `gorm:"embedded;embeddedPrefix:content_license_"`
	ContentType    string                   `gorm:"not null"`
	SizeBytes      int64                    `gorm:"not null"`
	SHA3Sum384     []byte                   `gorm:"index"`
	Location       datatypes.JSON           `gorm:"type:jsonb;not null"`
	CreatedAt      time.Time                `gorm:"autoCreateTime;not null;comment:The time the record was created;<-:create"`
	CreatedFromIP  string                   `gorm:"<-:create"`
	UpdatedAt      time.Time                `gorm:"autoUpdateTime;comment:The time the record was updated"`
	IsUserMedia    bool
}
