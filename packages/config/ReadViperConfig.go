// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package config

import (
	"bytes"
	_ "embed"
	"errors"
	"os"
	"path/filepath"
	"strings"

	"git.gay/gofedi/fediserv/packages/helper"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

//go:embed configs/default.yaml
var defaultConfig []byte

//go:embed configs/overrides.yaml
var defaultOverrides []byte

//go:embed configs/internal.yaml
var internalConfig []byte

func ReadViperConfig() (*Configuration, error) {
	v := viper.New()
	v.SetConfigType("yaml")

	homeDir, err := os.UserHomeDir()
	if err != nil {
		return nil, err
	}

	userConfig := filepath.Join(homeDir, ".fediserv.yaml")

	logrus.Info("loading user config")
	if err := ensureDefaultOverrides(userConfig); err != nil {
		return nil, err
	}

	logrus.Info("loading default config")
	if err := v.ReadConfig(bytes.NewReader(defaultConfig)); err != nil {
		return nil, err
	}
	logrus.Info("loading internal config")
	if err := v.ReadConfig(bytes.NewReader(internalConfig)); err != nil {
		return nil, err
	}

	if _, err := os.Stat(userConfig); err == nil {
		v.SetConfigFile("./fediserv.yaml")
		v.SetConfigFile("/etc/fediserv.yaml")
		v.SetConfigFile(userConfig)

		if err := v.MergeInConfig(); err != nil {
			return nil, err
		}
	}

	// Environment overrides
	v.SetEnvPrefix("FEDISERV")
	v.SetEnvKeyReplacer(strings.NewReplacer(".", "_"))
	v.AutomaticEnv()

	var cfg Configuration

	if err := v.Unmarshal(&cfg); err != nil {
		return nil, err
	}

	cfg.Version = helper.VersionString()

	// TO-DO: watch config and reload on changes, see https://github.com/spf13/viper#watching-and-re-reading-config-files

	logrus.Debugf("effective read configuration: %v", v.AllSettings())

	return &cfg, nil
}

func ensureDefaultOverrides(configPath string) error {
	_, err := os.Stat(configPath)
	if err == nil {
		return nil
	}
	if !errors.Is(err, os.ErrNotExist) {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(configPath), 0755); err != nil {
		return err
	}
	logrus.Warnf("Writing default override file to %s", configPath)
	return os.WriteFile(configPath, defaultOverrides, 0644)
}
