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
	PostedBy       ProfileId `toml:"posted_by" yaml:"postedBy" json:"posted_by" bson:"posted_by" xml:"PostedBy" db:"author" gorm:"index"`
	FirstPublished time.Time `toml:"first_published" yaml:"firstPublished" json:"first_published" bson:"first_published" xml:"FirstPublished" db:"first_published" gorm:"index"`
	PublishedHere  time.Time `toml:"published_here" yaml:"publishedHere" json:"published_here" bson:"published_here" xml:"PublishedHere" db:"published_here" gorm:"index,autoCreateTime"`
}
