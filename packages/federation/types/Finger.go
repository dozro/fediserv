// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

type ActorFingerLink struct {
	Rel  string `json:"rel"`
	Type string `json:"type"`
	Href string `json:"href"`
}

type ActorFinger struct {
	Subject string            `json:"subject"`
	Aliases []string          `json:"aliases"`
	Links   []ActorFingerLink `json:"links"`
}
