// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

import simplesTypes "git.gay/gofedi/fediserv/packages/types/simples"

type KeyPair struct {
	Id         simplesTypes.Id `json:"id" yaml:"id" xml:"Id" gorm:"primaryKey" bson:"_id"`
	UserId     ProfileId       `json:"user_id" xml:"UserId" gorm:"index" bson:"user_id"`
	KeyType    string          `json:"key_type" xml:"KeyType" db:"key_type" bson:"key_type"`
	PublicKey  string          `json:"public_key" xml:"PublicKey" db:"public_key"`
	PrivateKey string          `json:"-" xml:"-" db:"private_key"`
}
