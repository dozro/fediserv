// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package routing

func IsLoopback(serverName string) bool {
	for _, server := range localServerNames {
		if serverName == server {
			return true
		}
	}
	return false
}
