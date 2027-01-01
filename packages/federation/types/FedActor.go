// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

import (
	"git.gay/gofedi/fediserv/packages/ns"
	"github.com/go-ap/jsonld"
)

type FedActor struct {
	ID                jsonld.IRI     `jsonld:"@id"`
	Context           jsonld.Context `jsonld:"@context"`
	Type              string         `jsonld:"type"` // e.g., "Person", "Service", "Application"
	PreferredUsername string         `jsonld:"preferredUsername"`
	IdentityHmac      []byte         `jsonld:"identityHmac"`
	Name              string         `jsonld:"name,omitempty"`
	Summary           string         `jsonld:"summary,omitempty"`

	// Required endpoints for federation
	Inbox     jsonld.IRI `jsonld:"inbox"`
	Outbox    jsonld.IRI `jsonld:"outbox"`
	Followers jsonld.IRI `jsonld:"followers,omitempty"`
	Following jsonld.IRI `jsonld:"following,omitempty"`

	PubKey *PublicKey `jsonld:"publicKey"`

	ManuallyApprovesFollowers bool         `jsonld:"manuallyApprovesFollowers"`
	Indexable                 bool         `jsonld:"indexable"`
	Discoverable              bool         `jsonld:"discoverable"`
	Url                       []jsonld.IRI `jsonld:"url"`
	ns.RobotsPolicy           `jsonld:"robots"`
	CollaborationAllowList    []jsonld.IRI `jsonld:"colaborationAllowList"`
}
