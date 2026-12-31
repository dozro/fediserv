// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

import simplesTypes "git.gay/gofedi/fediserv/packages/types/simples"

type ExternalMetaLink struct {
	Id     simplesTypes.Id `json:"id" yaml:"id" xml:"Id" gorm:"primaryKey" bson:"_id"`
	UserId simplesTypes.Id `json:"user_id" xml:"UserId" gorm:"index" bson:"user_id"`
	Url    string          `json:"url" yaml:"url" xml:"url" bson:"url"`
	Type   string          `json:"type" yaml:"type" xml:"type" bson:"type"`
}
