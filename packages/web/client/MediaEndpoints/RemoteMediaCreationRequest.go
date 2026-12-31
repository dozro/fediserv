// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package ClientMediaEndpoints

import metaTypes "git.gay/gofedi/fediserv/packages/types/meta"

type RemoteMediaCreationRequest struct {
	RemoteUrl      string                   `json:"remote_url"`
	AltText        string                   `json:"alt_text"`
	Attribution    metaTypes.Attribution    `json:"attribution"`
	ContentLicense metaTypes.ContentLicense `json:"content_license"`
}
