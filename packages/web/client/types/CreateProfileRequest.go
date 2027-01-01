// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package clientTypes

import "git.gay/gofedi/fediserv/packages/types"

type CreateProfileRequest struct {
	ProfileData types.SimpleProfileDataStub `json:"profile_data" yaml:"profile_data" xml:"ProfileData"`
}
