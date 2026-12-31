// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package mediaTypes

type S3File struct {
	Bucket    string  `json:"bucket"`
	Key       string  `json:"key"`
	Region    string  `json:"region"`
	VersionID *string `json:"version_id,omitempty"`
}
