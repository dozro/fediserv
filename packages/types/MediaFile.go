// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

type MediaFileI interface {
	GetStaticUrl() string
	IsLocal() bool
	NeedsToBeProxied() bool
}

type MediaFile struct {
	Id            Id           `json:"id" yaml:"id" xml:"Id" bson:"_id" gorm:"primaryKey"`
	Type          string       `json:"type" yaml:"type" xml:"Type" bson:"type"`
	FSMediaFileId string       `json:"fs_media_file_id,omitempty" yaml:"fsMediaFileId,omitempty" xml:"FSMediaFileId,omitempty" bson:"fs_media_file_id,omitempty" gorm:"column:fs_media_file_id"`
	FSMediaFile   *FSMediaFile `json:"fs_media_file,omitempty" yaml:"fsMediaFile,omitempty" xml:"FSMediaFile,omitempty" bson:"fs_media_file,omitempty" gorm:"foreignKey:FSMediaFileId;references:id"`
}

func (m MediaFile) GetStaticUrl() string {
	if m.Type == "fs" && m.FSMediaFile != nil {
		return m.FSMediaFile.GetStaticUrl()
	}
	return ""
}

func (m MediaFile) IsLocal() bool {
	if m.Type == "fs" && m.FSMediaFile != nil {
		return m.FSMediaFile.IsLocal()
	}
	return false
}

func (m MediaFile) NeedsToBeProxied() bool {
	if m.Type == "fs" && m.FSMediaFile != nil {
		return m.FSMediaFile.NeedsToBeProxied()
	}
	return false
}
