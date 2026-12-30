// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

import (
	"github.com/emersion/go-jsonld"
)

type FedActor struct {
	ID      string       `jsonld:"@id"`
	Type    jsonld.Type  `jsonld:"urn:jsonld:type:Person"` // or omit URI suffix to accept any type
	Inbox   string       `jsonld:"https://www.w3.org/ns/activitystreams#inbox"`
	Outbox  string       `jsonld:"https://www.w3.org/ns/activitystreams#outbox"`
	Name    string       `jsonld:"https://www.w3.org/ns/activitystreams#name"`
	PubKey  *PublicKey   `jsonld:"https://w3id.org/security/v1#publicKey"`
}
