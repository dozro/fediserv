// Copyright 2026 Rye
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package logger

import (
	"fmt"

	"git.gay/gofedi/fediserv/packages/helper"
	"github.com/sirupsen/logrus"
)

type LogBuilder interface {
	BuildLogString(format string, formatArgs ...interface{}) string
}

type NoFedLog struct {
	Servername string
	CurrentOp  string
}

type FedClientLog struct {
	Servername string
	CurrentOp  string
	Target     string
}

type ClientLog struct {
	Servername string
	CurrentOp  string
	ClientIP   string
}

type FedLog struct {
	Servername       string
	CurrentOp        string
	Origin           string
	IsOriginVerified bool
	Auth             string
}

type FrontendLog struct {
	Servername  string
	CurrentOp   string
	ClientIP    string
	CurrentSite string
}

func (l FrontendLog) BuildLogString(format string, formatArgs ...interface{}) string {
	return fmt.Sprintf("(%s for %s from %s on %s): %s", l.CurrentOp, l.Servername, l.ClientIP, l.CurrentSite, fmt.Sprintf(format, formatArgs...))
}

func (l NoFedLog) BuildLogString(format string, formatArgs ...interface{}) string {
	return fmt.Sprintf("(%s for %s): %s", l.CurrentOp, l.Servername, fmt.Sprintf(format, formatArgs...))
}

func (l FedClientLog) BuildLogString(format string, formatArgs ...interface{}) string {
	return fmt.Sprintf("(%s for %s as consumer with %s as remote): %s", l.CurrentOp, l.Servername, l.Target, fmt.Sprintf(format, formatArgs...))
}

func (l ClientLog) BuildLogString(format string, formatArgs ...interface{}) string {
	return fmt.Sprintf("(%s for %s as consumer triggered by %s): %s", l.CurrentOp, l.Servername, l.ClientIP, fmt.Sprintf(format, formatArgs...))
}

func (l FedLog) BuildLogString(format string, formatArgs ...interface{}) string {
	return fmt.Sprintf("(%s for %s from %s %s): %s", l.CurrentOp, l.Servername, l.Origin, helper.ConditionSelect[string](l.IsOriginVerified, "[verified]", "[not verified]"), fmt.Sprintf(format, formatArgs...))
}

func DebugLog(logArgs LogBuilder, format string, args ...interface{}) {
	logrus.Debug(logArgs.BuildLogString(format, args...))
}

func InfoLog(logArgs LogBuilder, format string, args ...interface{}) {
	logrus.Info(logArgs.BuildLogString(format, args...))
}

func SecurityLog(logArgs LogBuilder, format string, args ...interface{}) {
	logrus.Warn(logArgs.BuildLogString(format, args...))
}

func ErrorLog(logArgs LogBuilder, format string, args ...interface{}) {
	logrus.Error(logArgs.BuildLogString(format, args...))
}
