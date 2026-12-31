// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package monitoring

import (
	"fmt"

	"git.gay/gofedi/fediserv/packages/config"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	healthcheck "github.com/tavsec/gin-healthcheck"
	"github.com/tavsec/gin-healthcheck/checks"
	hconfig "github.com/tavsec/gin-healthcheck/config"
)

func GlobalHealthcheckStandalone(cfg *config.Configuration) {
	logrus.Debugf("Starting global healthcheck on port %d, and listening on %s", cfg.MonitoringConfig.ListeningConfig.Port, cfg.MonitoringConfig.ListeningConfig.InterfaceAddress)
	r := gin.Default()

	msDNSResolverTest := NewDNSCheck("mastodon.social", "federation-dns-mastodon-social")
	tsDNSResolverTest := NewDNSCheck("transfem.social", "federation-dns-transfem-social")

	err := healthcheck.New(r, hconfig.DefaultConfig(), []checks.Check{msDNSResolverTest, tsDNSResolverTest})
	if err != nil {
		logrus.Fatal(err)
	}

	go func() {
		err := r.Run(fmt.Sprintf("%s:%d", cfg.MonitoringConfig.ListeningConfig.InterfaceAddress, cfg.MonitoringConfig.ListeningConfig.Port))
		if err != nil {
			logrus.Fatal(err)
		}
	}()
}
