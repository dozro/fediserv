// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package main

import (
	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/helper"
	"git.gay/gofedi/fediserv/packages/starter"
	"github.com/sirupsen/logrus"
)

func main() {

	if helper.IsDevBuild {
		logrus.SetLevel(logrus.DebugLevel)
		logrus.Warn("You are running a dev build. Will now overwrite the set log level and set it to debug")
	}
	conf, err := config.ReadViperConfig()
	if err != nil {
		logrus.Panicf("failed to read config, will exit NOW. The error was %v", err)
	}
	if conf.InternalConfigReadCheck != "583c7b" {
		logrus.Panicf("the config could not be read correctly, check the config syntax and parameter names and if you set the control number correctly. If you see this as user, THIS IS A BUG and SHOULD NOT HAPPEN. You did NOTHING wrong. Please report the bug at your convenience.")
	}
	logrus.Infof("starting fediserv. Version: %s", conf.ProductConfig.SoftName)
	go starter.Start(conf)
	select {}
}
