// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

type FedResourceLink struct {
	Href string `json:"href" yaml:"href" xml:"Href" bson:"href"`
	Type string `json:"type" yaml:"type" xml:"Type" bson:"type"`
	Rel  string `json:"rel" yaml:"rel" xml:"Rel" bson:"rel"`
}
