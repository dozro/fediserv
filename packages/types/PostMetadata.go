// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

import (
	"encoding/json"
	"time"

	"git.gay/gofedi/fediserv/packages/apcrypto"
	"git.gay/gofedi/fediserv/packages/ns"
	metaTypes "git.gay/gofedi/fediserv/packages/types/meta"
	simplesTypes "git.gay/gofedi/fediserv/packages/types/simples"
)

type PostMetadata struct {
	PostId         PostId                `json:"post_id" xml:"PostId" gorm:"primaryKey"`
	PostedById     ProfileId             `json:"user_id" xml:"UserId" gorm:"index"`
	PostedBy       Profile               `json:"-" xml:"-" gorm:"foreignKey:PostedById;references:ProfileId;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;"`
	Attribution    metaTypes.Attribution `gorm:"embedded;embeddedPrefix:attribution_"`
	FirstPublished time.Time             `json:"first_published" gorm:"index"`
	PublishedHere  time.Time             `json:"published_here" gorm:"index;autoCreateTime;<-:false"`
	//Hashtags       []simplesTypes.Hashtag `json:"hash_tags"`
	ns.RobotsPolicy
	Colaborators         []simplesTypes.IRI `gorm:"serializer:json"`
	ContentIntegrityHmac []byte             `gorm:"type:bytes;serializer:gob"`
	IntegrityHmac        []byte             `gorm:"type:bytes;serializer:gob"`
}

func (pm *PostMetadata) CalculatePostMetadataIntegrityHmac(key []byte) ([]byte, error) {
	pl := PostMetadata{
		PostId: pm.PostId,
	}
	plJsonB, err := json.Marshal(pl)
	if err != nil {
		return nil, err
	}
	return apcrypto.SignHmacMsg(key, plJsonB), nil
}
