// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

type ProfileMetadata struct {
	// IsBot indicates whether the profile is a bot or not.
	IsBot         bool       `json:"is_bot" yaml:"isBot" xml:"IsBot" bson:"is_bot" db:"is_bot"`
	ApprovedBy    *ProfileId `json:"approved_by,omitempty" yaml:"approvedBy" xml:"ApprovedBy" bson:"approved_by" db:"approved_by" gorm:"index"`
	RemoteAliases []string   `json:"remote_aliases,omitempty" yaml:"remoteAliasses" xml:"RemoteAliasses" bson:"remote_aliasses" db:"remote_aliasses" gorm:"serializer:json"`
	// CreatedAt is the time when the profile was created.
	CreatedAt int64 `json:"created_at" yaml:"createdAt" xml:"CreatedAt" bson:"created_at" db:"created_at" gorm:"autoCreateTime"`
	// ModifiedAt is the time when the profile was last modified.
	ModifiedAt int64 `json:"modified_at" yaml:"modifiedAt" xml:"ModifiedAt" bson:"modified_at" db:"modified_at" gorm:"autoUpdateTime"`
}
