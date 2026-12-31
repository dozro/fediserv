// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package apcontext

import "github.com/go-ap/jsonld"

var ContextElementToot = jsonld.ContextElement{Term: "toot", IRI: jsonld.IRI("http://joinmastodon.org/ns#")}
var ContextElementEmoji = jsonld.ContextElement{Term: "emoji", IRI: jsonld.IRI("toot:Emoji")}
var ContextElementDiscoverable = jsonld.ContextElement{Term: "discoverable", IRI: jsonld.IRI("toot:discoverable")}
var ContextElementFeatured = jsonld.ContextElement{Term: "featured", IRI: jsonld.IRI("toot:featured")}
var ContextElementIndexable = jsonld.ContextElement{Term: "indexable", IRI: jsonld.IRI("toot:indexable")}
