// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: Apache-2.0

package ipallocator

import (
	"context"
	"net/netip"
	"slices"
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/runtime/schema"
)

type testRequester struct {
	requests []Request
}

func (r *testRequester) GetRequests() []Request {
	return r.requests
}

func (r *testRequester) SetIP(idx int, addr netip.Addr) {
	r.requests[idx].Addr = addr
}

type recordingAllocator struct {
	family   corev1.IPFamily
	released []netip.Addr
}

func (a *recordingAllocator) IPFamily() corev1.IPFamily {
	return a.family
}

func (a *recordingAllocator) Allocate(context.Context, *Claimer, netip.Addr) error {
	return nil
}

func (a *recordingAllocator) AllocateNext(context.Context, *Claimer) (netip.Addr, error) {
	return netip.Addr{}, nil
}

func (a *recordingAllocator) Release(_ context.Context, _ *Claimer, ip netip.Addr) error {
	a.released = append(a.released, ip)
	return nil
}

func (a *recordingAllocator) DryRun() Interface {
	return a
}

func TestAllocatorsAllocateUpdateRevertReleasesAllocatedIPs(t *testing.T) {
	oldIP := netip.MustParseAddr("10.0.0.1")
	newIP := netip.MustParseAddr("10.0.0.2")
	oldRequester := &testRequester{requests: []Request{{IPFamily: corev1.IPv4Protocol, Addr: oldIP}}}
	newRequester := &testRequester{requests: []Request{{IPFamily: corev1.IPv4Protocol, Addr: newIP}}}
	allocator := &recordingAllocator{family: corev1.IPv4Protocol}
	oldObj := &corev1.ConfigMap{ObjectMeta: metav1.ObjectMeta{Name: "test", Namespace: "default"}}
	newObj := oldObj.DeepCopy()

	allocators := NewAllocators(
		map[corev1.IPFamily]Interface{corev1.IPv4Protocol: allocator},
		schema.GroupVersion{Version: "v1"},
		"ConfigMap",
		"configmaps",
		func(obj runtime.Object) (Requester, error) {
			if obj == oldObj {
				return oldRequester, nil
			}
			return newRequester, nil
		},
	)

	transaction, err := allocators.AllocateUpdate(context.Background(), newObj, oldObj, false)
	if err != nil {
		t.Fatalf("AllocateUpdate() error = %v", err)
	}
	transaction.Revert()

	if want := []netip.Addr{newIP}; !slices.Equal(allocator.released, want) {
		t.Errorf("Revert() released IPs = %v, want %v; old IP %s must remain allocated", allocator.released, want, oldIP)
	}
}
