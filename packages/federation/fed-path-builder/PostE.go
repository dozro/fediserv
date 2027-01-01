package fedpathbuilder

import (
	"fmt"

	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/constants"
	"git.gay/gofedi/fediserv/packages/helper"
	"git.gay/gofedi/fediserv/packages/types"
	"github.com/go-ap/jsonld"
)

func PostIRIBuilder(cnf *config.ServerConfig, actorId types.ProfileId, postId types.PostId) jsonld.IRI {
	u := helper.UrlBuilder(cnf.ServerName, fmt.Sprintf("%s/%s/!/%s", constants.FedActorFollowingPath, actorId, postId))
	return jsonld.IRI(u.String())
}
