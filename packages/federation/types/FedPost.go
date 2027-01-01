// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package types

import (
	"time"

	"github.com/go-ap/jsonld"
)

type FedPost struct {
	ID            jsonld.IRI     `jsonld:"@id"`
	Context       jsonld.Context `jsonld:"@context"`
	Type          string         `jsonld:"type"`
	Published     time.Time      `jsonld:"published"`
	Summary       string         `jsonld:"summary"`
	InReplyTo     jsonld.IRI     `jsonld:"inReplyTo"`
	Url           jsonld.IRI     `jsonld:"url"`
	AttributedTo  jsonld.IRI     `jsonld:"attributedTo"`
	To            []jsonld.IRI   `jsonld:"to"`
	Cc            []jsonld.IRI   `jsonld:"cc"`
	Sensitive     bool           `jsonld:"sensitive"`
	PostContext   jsonld.IRI     `jsonld:"context"`
	AtomUri       jsonld.IRI     `jsonld:"atomUri"`
	Content       string         `jsonld:"content"`
	ContentHmac   []byte         `jsonld:"postContentHmac"`
	DiscussionUrl jsonld.IRI     `jsonld:"discussionUrl"`
	Colaborators  []jsonld.IRI   `jsonld:"colaborators"`
}
