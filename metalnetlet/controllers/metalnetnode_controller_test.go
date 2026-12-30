// SPDX-FileCopyrightText: Contributors to the IronCore project
// SPDX-License-Identifier: Apache-2.0

package controllers

import (
	"github.com/ironcore-dev/ironcore-net/api/core/v1alpha1"
	. "github.com/ironcore-dev/ironcore/utils/testing"
	metalnetv1alpha1 "github.com/ironcore-dev/metalnet/api/v1alpha1"
	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"
	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"sigs.k8s.io/controller-runtime/pkg/client"
	. "sigs.k8s.io/controller-runtime/pkg/envtest/komega"
)

const keepFinalizer = "test.ironcore.dev/keep-alive"

// createMetalnetNetwork creates a metalnet Network carrying the given finalizers. The Network is
// force-deleted on cleanup, regardless of the finalizers it still carries.
func createMetalnetNetwork(ctx SpecContext, metalnetNs *corev1.Namespace, id int32, finalizers ...string) *metalnetv1alpha1.Network {
	GinkgoHelper()

	network := &metalnetv1alpha1.Network{
		ObjectMeta: metav1.ObjectMeta{
			Namespace:    metalnetNs.Name,
			GenerateName: "network-",
			Finalizers:   finalizers,
		},
		Spec: metalnetv1alpha1.NetworkSpec{ID: id},
	}
	Expect(k8sClient.Create(ctx, network)).To(Succeed())

	DeferCleanup(func(ctx SpecContext) {
		base := network.DeepCopy()
		network.Finalizers = nil
		Expect(client.IgnoreNotFound(k8sClient.Patch(ctx, network, client.MergeFrom(base)))).To(Succeed())
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, network))).To(Succeed())
	})
	return network
}

// createLiveMetalnetNode creates an additional metalnet Node. The Node is force-deleted on cleanup,
// regardless of the finalizers the controller may have added to it.
func createLiveMetalnetNode(ctx SpecContext) *corev1.Node {
	GinkgoHelper()

	node := &corev1.Node{ObjectMeta: metav1.ObjectMeta{GenerateName: "live-node-"}}
	Expect(k8sClient.Create(ctx, node)).To(Succeed())

	DeferCleanup(func(ctx SpecContext) {
		base := node.DeepCopy()
		node.Finalizers = nil
		Expect(client.IgnoreNotFound(k8sClient.Patch(ctx, node, client.MergeFrom(base)))).To(Succeed())
		Expect(client.IgnoreNotFound(k8sClient.Delete(ctx, node))).To(Succeed())
	})
	return node
}

var _ = Describe("MetalnetNodeController", func() {
	Context("node reconciliation and deletion", func() {
		metalnetNs := SetupNamespace(&k8sClient)
		SetupTest(metalnetNs)

		metalnetNode := SetupMetalnetNode()

		It("should reconcile the metalnet nodes with the nodes", func(ctx SpecContext) {
			By("waiting for the metalnet node to have a finalizer")
			Eventually(Object(metalnetNode)).Should(HaveField("Finalizers", []string{metalnetNodeFinalizer}))

			By("waiting for the corresponding node to appear")
			node := &v1alpha1.Node{
				ObjectMeta: metav1.ObjectMeta{
					Name: PartitionNodeName(partitionName, metalnetNode.Name),
				},
			}
			Eventually(Object(node)).Should(HaveField("Labels", map[string]string{
				"the":                           "node",
				v1alpha1.TopologyPartitionLabel: partitionName,
			}))

			By("deleting the metalnet node")
			Expect(k8sClient.Delete(ctx, metalnetNode)).To(Succeed())

			By("waiting for the node to be gone")
			Eventually(Get(node)).Should(Satisfy(apierrors.IsNotFound))
		})

		It("should remove the node's finalizer from networks when the node is deleted", func(ctx SpecContext) {
			By("waiting for the metalnet node to have a finalizer")
			Eventually(Object(metalnetNode)).Should(HaveField("Finalizers", []string{metalnetNodeFinalizer}))

			By("creating a network that carries the node's finalizer")
			network := createMetalnetNetwork(ctx, metalnetNs, 300,
				metalnetNetworkFinalizerPrefix+metalnetNode.Name,
				keepFinalizer,
			)

			By("deleting the metalnet node")
			Expect(k8sClient.Delete(ctx, metalnetNode)).To(Succeed())

			By("waiting for the node's finalizer to be removed while unrelated finalizers remain")
			Eventually(Object(network)).Should(HaveField("Finalizers", []string{keepFinalizer}))
		})

		It("should only remove the gone node's finalizer and retain other nodes' finalizers", func(ctx SpecContext) {
			By("waiting for the metalnet node to have a finalizer")
			Eventually(Object(metalnetNode)).Should(HaveField("Finalizers", []string{metalnetNodeFinalizer}))

			By("creating another live metalnet node")
			otherNode := createLiveMetalnetNode(ctx)

			By("creating a network carrying finalizers for the gone node and for the other live node")
			goneFinalizer := metalnetNetworkFinalizerPrefix + metalnetNode.Name
			otherFinalizer := metalnetNetworkFinalizerPrefix + otherNode.Name
			network := createMetalnetNetwork(ctx, metalnetNs, 301, goneFinalizer, otherFinalizer)

			By("deleting the metalnet node")
			Expect(k8sClient.Delete(ctx, metalnetNode)).To(Succeed())

			By("waiting for only the gone node's finalizer to be removed")
			Eventually(Object(network)).Should(HaveField("Finalizers", []string{otherFinalizer}))
			Consistently(Object(network)).Should(HaveField("Finalizers", []string{otherFinalizer}))
		})
	})

	// These specs cover nodes that are gone without the controller having observed their deletion,
	// e.g. because the node was deleted while the controller was down. Such nodes can only be
	// discovered through the finalizers they left on Networks.
	Context("networks carrying a finalizer of a node that is gone", func() {
		metalnetNs := SetupNamespace(&k8sClient)

		const goneNodeName = "gone-node"
		const goneFinalizer = metalnetNetworkFinalizerPrefix + goneNodeName
		var existingNetwork *metalnetv1alpha1.Network

		// Registered before SetupTest so that the network exists before the manager starts.
		BeforeEach(func(ctx SpecContext) {
			existingNetwork = createMetalnetNetwork(ctx, metalnetNs, 200, goneFinalizer, keepFinalizer)
		})

		SetupTest(metalnetNs)

		It("should remove the finalizer from a network that existed before the controller started", func() {
			Eventually(Object(existingNetwork)).Should(HaveField("Finalizers", []string{keepFinalizer}))
		})

		It("should remove the finalizer from a network created while the controller is running", func(ctx SpecContext) {
			network := createMetalnetNetwork(ctx, metalnetNs, 201, goneFinalizer, keepFinalizer)

			Eventually(Object(network)).Should(HaveField("Finalizers", []string{keepFinalizer}))
		})
	})

	Context("networks carrying a finalizer of a node that still exists", func() {
		metalnetNs := SetupNamespace(&k8sClient)

		var (
			liveNode        *corev1.Node
			liveFinalizer   string
			existingNetwork *metalnetv1alpha1.Network
		)

		// Registered before SetupTest so that both objects exist before the manager starts.
		BeforeEach(func(ctx SpecContext) {
			liveNode = createLiveMetalnetNode(ctx)
			liveFinalizer = metalnetNetworkFinalizerPrefix + liveNode.Name
			existingNetwork = createMetalnetNetwork(ctx, metalnetNs, 210, liveFinalizer, keepFinalizer)
		})

		SetupTest(metalnetNs)

		It("should retain the finalizer", func(ctx SpecContext) {
			By("waiting for the live node to be reconciled")
			Eventually(Object(liveNode)).Should(HaveField("Finalizers", ContainElement(metalnetNodeFinalizer)))

			By("creating another network carrying the live node's finalizer while the controller is running")
			network := createMetalnetNetwork(ctx, metalnetNs, 211, liveFinalizer, keepFinalizer)

			By("verifying that the finalizer is retained on both networks")
			Consistently(Object(existingNetwork)).Should(HaveField("Finalizers", ContainElement(liveFinalizer)))
			Consistently(Object(network)).Should(HaveField("Finalizers", ContainElement(liveFinalizer)))
		})
	})
})
