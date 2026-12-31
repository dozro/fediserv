// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package starter

import (
	"git.gay/gofedi/fediserv/packages/config"
	"git.gay/gofedi/fediserv/packages/helper"
	"git.gay/gofedi/fediserv/packages/monitoring"
	"git.gay/gofedi/fediserv/packages/routing"
	"github.com/sirupsen/logrus"
)

func Start(cfg *config.Configuration) {
	logrus.Info("Starting server")
	if cfg == nil {
		logrus.Panic("config is not allowed to be undefined")
	}
	logrus.Infof("Version: %s", cfg.Version)
	logrus.Infof("Say hi to %s", cfg.ProductConfig.CodeName)
	logrusLevelSetter(cfg.LoggerConfig.LogLevel)
	if helper.IsDevBuild {
		logrusLevelSetter(5)
		logrus.Warn("You are running a dev build. Will now overwrite the set log level and set it to debug")
	}
	StartDbClient(cfg)
	go routing.SetupInternalRouters(cfg)
	for _, serverConfig := range cfg.ServerConfig {
		logrus.Infof("trying to start server for %s in own routine", serverConfig.ServerName)
		go startFor(&serverConfig, cfg)
		// go crypto.SetUp(serverConfig.ServerName)
	}
	if cfg.MonitoringConfig.Enabled {
		logrus.Info("Starting monitoring")
		go monitoring.GlobalHealthcheckStandalone(cfg)
	}
	//if cfg.ContentRepo.Enabled {
	//	logrus.Info("Starting content repository")
	//	go contentrepository.StandaloneMediaRepo(&cfg.ContentRepo)
	//}
	//go scheduler.StartGlobalScheduler(&cfg)
}

func StartDbClient(cfg *config.Configuration) {
	logrus.Info("Starting database client")
}

func logrusLevelSetter(level int) {
	switch level {
	case 0:
		logrus.Info("Log level set to panic")
		logrus.SetLevel(logrus.PanicLevel)
	case 1:
		logrus.Info("Log level set to fatal")
		logrus.SetLevel(logrus.FatalLevel)
	case 2:
		logrus.Info("Log level set to error")
		logrus.SetLevel(logrus.ErrorLevel)
	case 3:
		logrus.Info("Log level set to warn")
		logrus.SetLevel(logrus.WarnLevel)
	case 4:
		logrus.Info("Log level set to info")
		logrus.SetLevel(logrus.InfoLevel)
	case 5:
		logrus.Info("Log level set to debug")
		logrus.SetLevel(logrus.DebugLevel)
	case 6:
		logrus.Info("Log level set to trace")
		logrus.SetLevel(logrus.TraceLevel)
	default:
		logrus.Warnf("Unknown log level %d, defaulting to info", level)
		logrus.SetLevel(logrus.InfoLevel)
	}
}
