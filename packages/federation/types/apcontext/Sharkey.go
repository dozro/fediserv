// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package apcontext

import "github.com/go-ap/jsonld"

var ContextElementSharkeyNs = jsonld.ContextElement{Term: "sk", IRI: jsonld.IRI("https://joinsharkey.org/ns#")}
var ContextElementSharkeyEnableRSS = jsonld.ContextElement{Term: "enableRss", IRI: jsonld.IRI("sk:enableRss")}
var ContextElementSharkeyHideOnlineStatus = jsonld.ContextElement{Term: "hideOnlineStatus", IRI: jsonld.IRI("sk:hideOnlineStatus")}
var ContextElementSharkeyListenbrainz = jsonld.ContextElement{Term: "listenbrainz", IRI: jsonld.IRI("sk:hideOnlineStatus")}
var ContextElementSharkeyBackgroundUrl = jsonld.ContextElement{Term: "backgroundUrl", IRI: jsonld.IRI("sk:backgroundUrl")}
