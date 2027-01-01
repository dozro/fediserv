// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package fileStorage

import simplesTypes "git.gay/gofedi/fediserv/packages/types/simples"

type FileStorageI interface {
	IsLocal() bool
	GetStaticUrlFor(fileId simplesTypes.FileId, proxied bool) string
	FileExists(fileId simplesTypes.FileId) (exists bool, checkErr error)
	GetFile(fileId simplesTypes.FileId) (fileBytes []byte, err error)
	DeleteFile(fileId simplesTypes.FileId) (delErr error)
	UploadFile(fileId simplesTypes.FileId, fileBytes []byte) (upErr error)
}
