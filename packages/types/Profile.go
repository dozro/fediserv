// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

import (
	"encoding/json"

	"git.gay/gofedi/fediserv/packages/apcrypto"
	"git.gay/gofedi/fediserv/packages/helper"
	mediaTypes "git.gay/gofedi/fediserv/packages/types/media"
	simplesTypes "git.gay/gofedi/fediserv/packages/types/simples"
	"gorm.io/datatypes"
)

// Profile represents the profile information of a actor
type Profile struct {
	ProfileId ProfileId `json:"profile_id" yaml:"profileId" xml:"ProfileId" bson:"profile_id" db:"profile_id" gorm:"primaryKey;<-:create"`
	// DisplayName defines how the Actor is displayed
	DisplayName string `json:"display_name" yaml:"displayName" xml:"DisplayName" bson:"display_name" db:"display_name"`
	// UserName is the handle
	UserName               string `json:"user_name" yaml:"userName" xml:"UserName" bson:"user_name" db:"user_name" gorm:"uniqueIndex;<-:create"`
	IdentityIntegrityCheck []byte `gorm:"<-:create;type:bytes;serializer:gob"`
	// Bio is a string that represents the user's bio. It may be empty if the user has not set a bio.
	Bio Text `json:"bio" yaml:"bio" xml:"Bio" bson:"bio" gorm:"embedded;embeddedPrefix:bio_text_"`
	// Avatar is a MediaFile that represents the user's profile picture.
	// may be empty if the user has not set a profile picture.
	Avatar   *mediaTypes.MediaRecord `json:"profile_pic" yaml:"profilePic" xml:"ProfilePic" bson:"profile_pic" db:"profile_pic" gorm:"foreignKey:AvatarId;references:MediaId"`
	AvatarId simplesTypes.Id         `json:"-" yaml:"-" xml:"-" bson:"avatar_id" gorm:"column:avatar_id"`
	// Pronouns is a string that represents the user's preferred pronouns.
	// may be empty if the user has not set any pronouns.
	Pronouns string `json:"pronouns" yaml:"pronouns" xml:"Pronouns" bson:"pronouns" db:"pronouns"`
	// IsRemote indicates whether the profile is from a remote server or not.
	IsRemote     bool                `json:"is_remote" yaml:"isRemote" xml:"IsRemote" bson:"is_remote" db:"is_remote"`
	Verification ProfileVerification `json:"verification" yaml:"verification" xml:"Verification" bson:"verification" db:"verification" gorm:"embedded;embeddedPrefix:verification_"`
	Metadata     ProfileMetadata     `json:"metadata" yaml:"metadata" xml:"Metadata" bson:"metadata" db:"metadata" gorm:"embedded;embeddedPrefix:meta_"`
	MetaLinks    []ExternalMetaLink  `json:"meta_link" yaml:"MetaLink" xml:"MetaLink" bson:"meta_link" db:"meta_links" gorm:"foreignKey:Id"`
	KeyPairs     []KeyPair           `json:"-" yaml:"-" bson:"key_pairs" db:"key_pairs" gorm:"foreignKey:UserId"`
	MainKeyPair  KeyPair             `json:"-" yaml:"-" bson:"main_key_pair" db:"main_key_pair" gorm:"foreignKey:UserId"`
	// AdditionalRawJson custom per-post json (ONLY allow this for your TRUSTED accounts)
	AdditionalRawJson      datatypes.JSON     `json:"additional_raw_json"`
	CollaborationAllowList []simplesTypes.IRI `json:"collab_allow_list" gorm:"serializer:json"`
}

func (p *Profile) CalculateProfileIdentityIntegrity(key []byte) ([]byte, error) {
	pl := Profile{
		ProfileId: p.ProfileId,
		UserName:  p.UserName,
	}
	plJsonB, err := json.Marshal(pl)
	if err != nil {
		return nil, err
	}
	return apcrypto.SignHmacMsg(key, plJsonB), nil
}

// SimpleProfileDataStub is what the client gives us in order to create a profile/user
type SimpleProfileDataStub struct {
	UserName     string             `json:"user_name" yaml:"userName" xml:"UserName" bson:"user_name"`
	DisplayName  *string            `json:"display_name,omitempty" yaml:"displayName" xml:"DisplayName" bson:"display_name"`
	Bio          *string            `json:"bio,omitempty" yaml:"bio" xml:"Bio" bson:"bio"`
	Indexable    *bool              `json:"indexable,omitempty" yaml:"indexable" xml:"indexable" bson:"indexable"`
	Discoverable *bool              `json:"discoverable,omitempty" yaml:"discoverable" xml:"discoverable" bson:"discoverable"`
	MetaLinks    []ExternalMetaLink `json:"meta_links"`
}

func NewProfileData(spds SimpleProfileDataStub, privateKey, publicKey, keyType, key, clientIp string) Profile {
	pId := ProfileId(simplesTypes.NewUUIDId())
	kP := KeyPair{
		Id:         simplesTypes.NewUUIDId(),
		UserId:     pId,
		KeyType:    keyType,
		PublicKey:  publicKey,
		PrivateKey: privateKey,
	}

	var userIsIndexable bool
	if spds.Indexable != nil {
		userIsIndexable = *spds.Indexable
	} else {
		userIsIndexable = false
	}
	var userIsDiscoverable bool
	if spds.Discoverable != nil {
		userIsDiscoverable = *spds.Discoverable
	} else {
		userIsDiscoverable = false
	}
	p := Profile{
		ProfileId:   pId,
		DisplayName: helper.ConditionSelect(spds.DisplayName != nil, *spds.DisplayName, spds.UserName),
		UserName:    spds.UserName,
		Bio: Text{
			PlainText: helper.ConditionSelect(spds.Bio != nil, *spds.Bio, ""),
		},
		Avatar:      nil,
		AvatarId:    simplesTypes.Id(""),
		Pronouns:    "",
		KeyPairs:    []KeyPair{kP},
		MainKeyPair: kP,
		IsRemote:    false,
		Metadata: ProfileMetadata{
			Indexable:     userIsIndexable,
			Discoverable:  userIsDiscoverable,
			CreatedFromIP: clientIp,
		},
	}
	p.IdentityIntegrityCheck, _ = p.CalculateProfileIdentityIntegrity([]byte(key))
	return p
}
