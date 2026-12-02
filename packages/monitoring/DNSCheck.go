// Copyright 2026 Rye
//
// This Source Code Form is subject to the terms of the Mozilla Public
// License, v. 2.0. If a copy of the MPL was not distributed with this
// file, you can obtain one at http://mozilla.org/MPL/2.0/.

package monitoring

import (
	"fmt"
	"net"
)

type DNSCheck struct {
	domainName string
	checkName  string
}

func NewDNSCheck(domainName, name string) *DNSCheck {
	return &DNSCheck{domainName: domainName, checkName: name}
}

func (c DNSCheck) Pass() bool {
	_, err := net.LookupHost(c.domainName)
	return err == nil
}

func (c DNSCheck) Name() string {
	return fmt.Sprintf("dns-check-%s", c.checkName)
}
