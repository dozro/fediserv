// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package clientTypes

import "git.gay/gofedi/fediserv/packages/types"

type CreateProfileResponse struct {
	Message             string          `json:"message"`
	ProfileId           types.ProfileId `json:"profile_id"`
	ProfileIdentityHMAC []byte          `json:"profile_hmac"`
}
