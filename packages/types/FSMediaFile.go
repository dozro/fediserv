// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

type FSMediaFile struct {
	Id       Id     `json:"id" yaml:"id" xml:"Id" gorm:"primaryKey" bson:"_id"`
	FilePath string `json:"file_path" yaml:"filePath" xml:"FilePath" gorm:"column:file_path,index"`
}

func (f FSMediaFile) GetStaticUrl() string {
	return f.FilePath
}

func (f FSMediaFile) IsLocal() bool {
	return true
}

func (f FSMediaFile) NeedsToBeProxied() bool {
	return true
}
