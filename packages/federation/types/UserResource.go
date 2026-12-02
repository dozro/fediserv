// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

type FedUserResource struct {
	Subject string            `json:"subject" yaml:"subject" xml:"Subject" bson:"subject"`
	Aliases []string          `json:"aliases" yaml:"aliases" xml:"Aliases" bson:"aliases"`
	Links   []FedResourceLink `json:"links" yaml:"links" xml:"Links" bson:"links"`
}
