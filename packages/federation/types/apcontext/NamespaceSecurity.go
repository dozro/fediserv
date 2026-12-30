package apcontext

import "github.com/go-ap/jsonld"

const IRINamespaceSecurity = jsonld.IRI("https://w3id.org/security/v1#")
var ContextElementSecurity = jsonld.ContextElement{Term: jsonld.NilTerm, IRI: IRINamespaceSecurity}
