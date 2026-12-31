package fedpathbuilder

import (
	"fmt"
	"net/url"

	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/constants"
	"git.gay/gofedi/fediserv/packages/helper"
	"git.gay/gofedi/fediserv/packages/types"
	"github.com/go-ap/jsonld"
)

func ActorEndpointURLBuilder(cnf *config.ServerConfig, actorId types.ProfileId) *url.URL {
	return helper.UrlBuilder(cnf.ServerName, fmt.Sprintf("%s/%s", constants.FedActorPath, actorId))
}

func ActorEndpointIRIBuilder(cnf *config.ServerConfig, actorId types.ProfileId) jsonld.IRI {
	return jsonld.IRI(ActorEndpointURLBuilder(cnf, actorId).String())
}

func ActorInboxURLBuilder(cnf *config.ServerConfig, actorId types.ProfileId) *url.URL {
	return helper.UrlBuilder(cnf.ServerName, fmt.Sprintf("%s/%s", constants.FedActorInboxPath, actorId))
}

func ActorInboxIRIBuilder(cnf *config.ServerConfig, actorId types.ProfileId) jsonld.IRI {
	return jsonld.IRI(ActorInboxURLBuilder(cnf, actorId).String())
}

func ActorOutboxURLBuilder(cnf *config.ServerConfig, actorId types.ProfileId) *url.URL {
	return helper.UrlBuilder(cnf.ServerName, fmt.Sprintf("%s/%s", constants.FedActorOutboxPath, actorId))
}

func ActorOutboxIRIBuilder(cnf *config.ServerConfig, actorId types.ProfileId) jsonld.IRI {
	return jsonld.IRI(ActorOutboxURLBuilder(cnf, actorId).String())
}

func ActorFollowersURLBuilder(cnf *config.ServerConfig, actorId types.ProfileId) *url.URL {
	return helper.UrlBuilder(cnf.ServerName, fmt.Sprintf("%s/%s", constants.FedActorFollowersPath, actorId))
}

func ActorFollowersIRIBuilder(cnf *config.ServerConfig, actorId types.ProfileId) jsonld.IRI {
	return jsonld.IRI(ActorFollowersURLBuilder(cnf, actorId).String())
}

func ActorFollowingURLBuilder(cnf *config.ServerConfig, actorId types.ProfileId) *url.URL {
	return helper.UrlBuilder(cnf.ServerName, fmt.Sprintf("%s/%s", constants.FedActorFollowingPath, actorId))
}

func ActorFollowingIRIBuilder(cnf *config.ServerConfig, actorId types.ProfileId) jsonld.IRI {
	return jsonld.IRI(ActorFollowingURLBuilder(cnf, actorId).String())
}
