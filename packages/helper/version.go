// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

//go:build !dev
// +build !dev

package helper

import (
	"fmt"
	"runtime/debug"
	"strings"
)

var (
	GitTag    string
	GitCommit string
	BuildDate string
)

const IsDevBuild = false

func fallBack() {
	if strings.TrimSpace(GitTag) != "" || strings.TrimSpace(GitCommit) != "" {
		return
	}
	info, _ := debug.ReadBuildInfo()
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			GitCommit = setting.Value
		case "vcs.time":
			BuildDate = setting.Value
		}
	}
	GitTag = "v0.0.0"
}

func VersionString() string {
	fallBack()
	return fmt.Sprintf("%s (%s, %s, default-build)", GitTag, GitCommit, BuildDate)
}
