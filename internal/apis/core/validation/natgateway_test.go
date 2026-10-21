// SPDX-FileCopyrightText: SAP SE or an SAP affiliate company and IronCore contributors
// SPDX-License-Identifier: Apache-2.0

package validation_test

import (
	"github.com/ironcore-dev/ironcore-net/internal/apis/core"
	"github.com/ironcore-dev/ironcore-net/internal/apis/core/validation"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	. "github.com/onsi/gomega/gstruct"
	"github.com/onsi/gomega/types"
	"k8s.io/apimachinery/pkg/util/validation/field"
)

var _ = Describe("NATGateway", func() {
	portsField := field.NewPath("spec").Child("portsPerNetworkInterface")

	DescribeTable("ValidatePortsPerNetworkInterface",
		func(ports int32, match types.GomegaMatcher) {
			Expect(validation.ValidatePortsPerNetworkInterface(ports, portsField)).To(match)
		},
		Entry("zero", int32(0), ContainElement(PointTo(MatchFields(IgnoreExtras, Fields{
			"Type":  Equal(field.ErrorTypeInvalid),
			"Field": Equal("spec.portsPerNetworkInterface"),
		})))),
		Entry("negative", int32(-1), ContainElement(PointTo(MatchFields(IgnoreExtras, Fields{
			"Type":  Equal(field.ErrorTypeInvalid),
			"Field": Equal("spec.portsPerNetworkInterface"),
		})))),
		Entry("too large", int32(64513), ContainElement(PointTo(MatchFields(IgnoreExtras, Fields{
			"Type":  Equal(field.ErrorTypeInvalid),
			"Field": Equal("spec.portsPerNetworkInterface"),
		})))),
		Entry("min int32", int32(-2147483648), Not(BeEmpty())),
		Entry("max int32", int32(2147483647), Not(BeEmpty())),
		Entry("below lower bound", int32(1), Not(BeEmpty())),
		Entry("lower bound", int32(2), BeEmpty()),
		Entry("typical", int32(1024), BeEmpty()),
		Entry("upper bound", int32(64512), BeEmpty()),
	)

	DescribeTable("ValidateNATGatewaySpecUpdate portsPerNetworkInterface ratcheting",
		func(oldPorts, newPorts int32, match types.GomegaMatcher) {
			oldSpec := &core.NATGatewaySpec{PortsPerNetworkInterface: oldPorts}
			newSpec := &core.NATGatewaySpec{PortsPerNetworkInterface: newPorts}
			Expect(validation.ValidateNATGatewaySpecUpdate(newSpec, oldSpec, field.NewPath("spec"))).To(match)
		},
		// Objects persisted before the field was validated may hold an invalid
		// value. Updates that leave it untouched must still be allowed, so the
		// object remains updatable (e.g. finalizers, labels, spec.ips) and the
		// value can be recovered to a valid one.
		Entry("unchanged invalid value", int32(0), int32(0), BeEmpty()),
		Entry("invalid value corrected", int32(0), int32(1024), BeEmpty()),
		Entry("valid to valid", int32(1024), int32(2048), BeEmpty()),
		Entry("valid to invalid", int32(1024), int32(0), ContainElement(PointTo(MatchFields(IgnoreExtras, Fields{
			"Type":  Equal(field.ErrorTypeInvalid),
			"Field": Equal("spec.portsPerNetworkInterface"),
		})))),
		Entry("invalid to other invalid", int32(-1), int32(0), ContainElement(PointTo(MatchFields(IgnoreExtras, Fields{
			"Type":  Equal(field.ErrorTypeInvalid),
			"Field": Equal("spec.portsPerNetworkInterface"),
		})))),
	)
})
