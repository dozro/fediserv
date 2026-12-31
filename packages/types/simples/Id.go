// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package simplesTypes

import (
	"uuid"

	"git.gay/gofedi/fediserv/packages/helper"
)

type Id string

func NewRandomId() Id {
	return Id(helper.RandomString(16))
}

func NewUUIDId() Id {
	return Id(uuid.NewV7().String())
}
