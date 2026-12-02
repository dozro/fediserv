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

type LogArgsNoFed struct {
	Servername string
	CurrentOp  string
}

type LogArgsFedClient struct {
	Servername string
	CurrentOp  string
	Target     string
}

type LogArgsFed struct {
	Servername       string
	CurrentOp        string
	Origin           string
	IsOriginVerified bool
	Auth             string
}

func logStringBuilderNoFed(logArgs LogArgsNoFed, format string, formatArgs ...interface{}) string {
	return fmt.Sprintf("(%s for %s): %s", logArgs.CurrentOp, logArgs.Servername, fmt.Sprintf(format, formatArgs...))
}

func logStringBuilderFedClient(logArgs LogArgsFedClient, format string, formatArgs ...interface{}) string {
	return fmt.Sprintf("(%s for %s as consumer with %s as remote): %s", logArgs.CurrentOp, logArgs.Servername, logArgs.Target, fmt.Sprintf(format, formatArgs...))
}

func logStringBuilderFed(logArgs LogArgsFed, format string, formatArgs ...interface{}) string {
	verificationString := helper.ConditionSelect[string](logArgs.IsOriginVerified, "[verified]", "[not verified]")
	return fmt.Sprintf("(%s for %s from %s %s): %s", logArgs.CurrentOp, logArgs.Servername, logArgs.Origin, verificationString, fmt.Sprintf(format, formatArgs...))
}

func DebugLog(logArgs LogArgsNoFed, format string, args ...interface{}) {
	logrus.Debug(logStringBuilderNoFed(logArgs, format, args...))
}

func DebugLogFederationClient(logArgs LogArgsFedClient, format string, args ...interface{}) {
	logrus.Debug(logStringBuilderFedClient(logArgs, format, args...))
}

func DebugLogFederation(logArgs LogArgsFed, format string, args ...interface{}) {
	logrus.Debug(logStringBuilderFed(logArgs, format, args...))
}

func ErrrorLog(logArgs LogArgsNoFed, format string, args ...interface{}) {
	logrus.Error(logStringBuilderNoFed(logArgs, format, args...))
}

func ErrrorLogFederation(logArgs LogArgsFed, format string, args ...interface{}) {
	logrus.Error(logStringBuilderFed(logArgs, format, args...))
}

func ErrorLogFederationClient(logArgs LogArgsFedClient, format string, args ...interface{}) {
	logrus.Error(logStringBuilderFedClient(logArgs, format, args...))
}
