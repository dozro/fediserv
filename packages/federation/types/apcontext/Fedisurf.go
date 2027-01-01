// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package apcontext

import "github.com/go-ap/jsonld"

var ContextElementFedisurfNs = jsonld.ContextElement{Term: "fedisurf", IRI: jsonld.IRI("https://fedisurf.k4tz.de/ns#")}
var ContextElementFsRobots = jsonld.ContextElement{Term: "robots", IRI: jsonld.IRI("fedisurf:RobotsPolicy")}
var ContextElementFsIdentityIntegrityServerHMAC = jsonld.ContextElement{Term: "identityHmac", IRI: jsonld.IRI("fedisurf:IdentityHmac")}
var ContextElementFsPostContentServerHMAC = jsonld.ContextElement{Term: "postContentHmac", IRI: jsonld.IRI("fedisurf:PostContentHmac")}
var ContextElementFsColab = jsonld.ContextElement{Term: "colaborators", IRI: jsonld.IRI("fedisurf:Colaborators")}
var ContextElementFsColabPolicy = jsonld.ContextElement{Term: "colaborationPolicy", IRI: jsonld.IRI("fedisurf:CollaborationPolicy")}
var ContextElementFsColabAllowedWith = jsonld.ContextElement{Term: "colaborationAllowList", IRI: jsonld.IRI("fedisurf:CollaborationAllowList")}
