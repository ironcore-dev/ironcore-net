// SPDX-FileCopyrightText: SAP SE or an SAP affiliate company and IronCore contributors
// SPDX-License-Identifier: Apache-2.0

package natgateway_test

import (
	"testing"

	"github.com/ironcore-dev/ironcore-net/apimachinery/api/net"
	"github.com/ironcore-dev/ironcore-net/internal/natgateway"
)

func TestAllocationRoundTripAtMinimumPorts(t *testing.T) {
	ip := net.MustParseIP("192.0.2.1")
	mgr := natgateway.NewAllocationManager(natgateway.MinPortsPerNetworkInterface, []net.IP{ip})

	gotIP, port, endPort, ok := mgr.UseNextFree()
	if !ok {
		t.Fatal("expected a free allocation")
	}
	if gotIP != ip {
		t.Errorf("expected IP %s, got %s", ip, gotIP)
	}
	if port != 1024 || endPort != 1025 {
		t.Errorf("expected port range [1024, 1025], got [%d, %d]", port, endPort)
	}

	restoredMgr := natgateway.NewAllocationManager(natgateway.MinPortsPerNetworkInterface, []net.IP{ip})
	if !restoredMgr.Use(gotIP, port, endPort) {
		t.Fatalf("expected allocated port range [%d, %d] to be restorable", port, endPort)
	}
}
