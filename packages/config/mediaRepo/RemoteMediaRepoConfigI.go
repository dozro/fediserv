// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package mediaRepoConfig

type RemoteMediaRepoVendor string

const (
	S3LikeRemoteMediaVendor   RemoteMediaRepoVendor = "s3like"
	AmazonS3RemoteMediaVendor RemoteMediaRepoVendor = "s3aws"
)

type RemoteMediaRepoConfigI interface {
	GetVendor() RemoteMediaRepoVendor
}
