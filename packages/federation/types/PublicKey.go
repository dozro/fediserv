// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

import "github.com/go-ap/jsonld"

type PublicKey struct {
	ID           jsonld.IRI `jsonld:"@id"`
	Owner        jsonld.IRI `jsonld:"https://w3id.org/security/v1#owner"`
	PublicKeyPem string     `jsonld:"https://w3id.org/security/v1#publicKeyPem"`
}
