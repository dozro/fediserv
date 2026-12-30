package apcontext

import "github.com/go-ap/jsonld"

const IRINamespaceActivitystreams  = jsonld.IRI("https://www.w3.org/ns/activitystreams#")

var ContextElementActivitystreams = jsonld.ContextElement{Term: jsonld.NilTerm, IRI: IRINamespaceActivitystreams}
