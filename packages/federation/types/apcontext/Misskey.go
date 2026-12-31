// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package apcontext

import "github.com/go-ap/jsonld"

var ContextElementMisskeyNs = jsonld.ContextElement{Term: "mk", IRI: jsonld.IRI("https://misskey-hub.net/ns#")}
var ContextElementIsCat = jsonld.ContextElement{Term: "isCat", IRI: jsonld.IRI("mk:isCat")}
