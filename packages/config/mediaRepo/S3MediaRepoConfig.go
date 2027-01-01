// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package mediaRepoConfig

type S3MediaRepoVendor string

const (
	S3MediaRepoVendorGeneric S3MediaRepoVendor = "generic"
	S3MediaRepoVendorAmazon  S3MediaRepoVendor = "amazon"
)

type S3MediaRepoConfig struct {
	Vendor          S3MediaRepoVendor `mapstructure:"vendor"`
	AccessKeyId     string            `mapstructure:"access_key_id"`
	SecretAccessKey string            `mapstructure:"secret_access_key"`
	Region          string            `mapstructure:"region"`
	Endpoint        string            `mapstructure:"endpoint"`
}

func (mrc *S3MediaRepoConfig) GetType() MediaRepoType {
	return S3MediaRepo
}
func (mrc *S3MediaRepoConfig) GetVendor() RemoteMediaRepoVendor {
	if mrc.Vendor == S3MediaRepoVendorAmazon {
		return AmazonS3RemoteMediaVendor
	} else {
		return S3LikeRemoteMediaVendor
	}
}
