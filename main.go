// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package main

import (
	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/starter"
	"github.com/sirupsen/logrus"
)

func main() {

	conf := config.ReadConfig()
	logrus.Infof("starting odyssey. Version: %s", conf.Version)
	go starter.Start(conf)
	select {}
}
