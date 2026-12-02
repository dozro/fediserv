package types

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
