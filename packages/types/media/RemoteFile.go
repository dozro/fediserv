// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package mediaTypes

import (
	"encoding/json"

	"git.gay/gofedi/fediserv/packages/helper"
	metaTypes "git.gay/gofedi/fediserv/packages/types/meta"
)

type RemoteFile struct {
	URL           string    `json:"url"`
	LocallyCopied bool      `json:"locally_copied"`
	LocalFile     LocalFile `json:"local_file" gorm:"embedded;embeddedPrefix:rm_local_"`
}

type RemoteFileMediaRecordCreationP struct {
	Url         string
	Filename    string
	AltText     string
	ContentType string
	SizeBytes   int64
	Sha3sum     []byte
	Attr        metaTypes.Attribution
	ClientIp    string
}

func NewRemoteFileMediaRecord(p RemoteFileMediaRecordCreationP) (mr *MediaRecord, err error) {
	rf := RemoteFile{
		URL: p.Url,
	}
	if p.Filename == "" {
		p.Filename = helper.RandomString(6)
	}
	rfS, err := json.Marshal(rf)
	if err != nil {
		return nil, err
	}
	mr = &MediaRecord{
		Kind:          FileKindRemote,
		Name:          p.Filename,
		AltText:       p.AltText,
		SizeBytes:     p.SizeBytes,
		SHA3Sum384:    p.Sha3sum,
		Attribution:   p.Attr,
		Location:      rfS,
		CreatedFromIP: p.ClientIp,
	}
	return mr, nil
}
