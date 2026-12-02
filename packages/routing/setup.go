// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package routing

import (
	"git.gay/gofedi/fediserv/packages/config"
	"github.com/sirupsen/logrus"
)

var localServerNames []string

func SetupInternalRouters(cfg *config.Configuration) {
	logrus.Infof("Starting internal routing")
	for _, svcfg := range cfg.ServerConfig {
		localServerNames = append(localServerNames, svcfg.ServerName)
	}
}
