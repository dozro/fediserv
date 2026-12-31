// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package apcontext

import "github.com/go-ap/jsonld"

var ContextElementFirefishNs = jsonld.ContextElement{Term: "ff", IRI: jsonld.IRI("https://joinfirefish.org/ns#")}
var ContextElementSpeakAsCat = jsonld.ContextElement{Term: "speakAsCat", IRI: jsonld.IRI("ff:speakAsCat")}
