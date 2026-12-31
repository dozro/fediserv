// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package apcontext

import "github.com/go-ap/jsonld"

var ContextElementSchemaNs = jsonld.ContextElement{Term: "schema", IRI: jsonld.IRI("http://schema.org#")}
var ContextElementPronouns = jsonld.ContextElement{Term: "pronouns", IRI: jsonld.IRI("schema:pronouns")}
var ContextElementDiscussionUrl = jsonld.ContextElement{Term: "discussionUrl", IRI: jsonld.IRI("schema:discussionUrl")}
