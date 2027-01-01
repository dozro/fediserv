// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package apcrypto

import (
	"crypto/hmac"
	"crypto/sha512"
)

func SignHmacMsg(key []byte, message []byte) (sign []byte) {
	mac := hmac.New(sha512.New, key)
	mac.Write(message)
	sign = mac.Sum(nil)
	return sign
}
