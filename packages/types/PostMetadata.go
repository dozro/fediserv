// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

import (
	"time"
)

type PostMetadata struct {
	PostId         PostId    `json:"post_id" xml:"PostId" gorm:"primaryKey"`
	PostedById     ProfileId `json:"user_id" xml:"UserId" gorm:"index"`
	PostedBy       Profile   `json:"-" xml:"-" gorm:"foreignKey:PostedById;references:ProfileId;constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`
	FirstPublished time.Time `json:"first_published" gorm:"index"`
	PublishedHere  time.Time `json:"published_here" gorm:"index,autoCreateTime"`
}
