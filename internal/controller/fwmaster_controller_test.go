package controller

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	samplecontrollerv1 "github.com/Yosshi72/fw-controller/api/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/client/fake"
	"sigs.k8s.io/controller-runtime/pkg/envtest"
)

// Exercise the real reconciliation path without modifying any firewall rules
// or requiring a cluster, including the status subresource.
func TestFwMasterReconcileCreatesFwLet(t *testing.T) {
	s := runtime.NewScheme()
	if err := samplecontrollerv1.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	c := fake.NewClientBuilder().WithScheme(s).WithStatusSubresource(&samplecontrollerv1.FwMaster{}).Build()
	checkFwMasterReconcile(t, c, s)
}

// Run the same assertions against a temporary Kubernetes API server and etcd.
// No production kubeconfig is read, and FwLet reconciliation is not started.
func TestFwMasterReconcileEnvtest(t *testing.T) {
	assets := os.Getenv("KUBEBUILDER_ASSETS")
	if assets == "" {
		t.Skip("set KUBEBUILDER_ASSETS (or run make test) for integration test")
	}
	useExistingCluster := false
	env := &envtest.Environment{
		BinaryAssetsDirectory: assets,
		CRDDirectoryPaths:     []string{filepath.Join("..", "..", "config", "crd", "bases")},
		ErrorIfCRDPathMissing: true,
		UseExistingCluster:    &useExistingCluster,
	}
	// Keep the ephemeral test API server on loopback even on hosts without a
	// default network route (for example, isolated CI runners).
	env.ControlPlane.GetAPIServer().Configure().
		Set("advertise-address", "127.0.0.1").
		Set("endpoint-reconciler-type", "none")
	cfg, err := env.Start()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := env.Stop(); err != nil {
			t.Error(err)
		}
	})
	s := runtime.NewScheme()
	if err := samplecontrollerv1.AddToScheme(s); err != nil {
		t.Fatal(err)
	}
	c, err := client.New(cfg, client.Options{Scheme: s})
	if err != nil {
		t.Fatal(err)
	}
	checkFwMasterReconcile(t, c, s)
}

func checkFwMasterReconcile(t *testing.T, c client.Client, s *runtime.Scheme) {
	t.Helper()
	ctx := context.Background()
	master := &samplecontrollerv1.FwMaster{
		ObjectMeta: metav1.ObjectMeta{Namespace: "default", Name: "master"},
		Spec: samplecontrollerv1.FwMasterSpec{
			Regions: []samplecontrollerv1.RegionSpec{
				{RegionName: "region-a", TrustIf: []string{"eth-a"}, UntrustIf: "eth-b"},
			},
			MgmtAddressRange: []string{"2001:db8::/64"},
		},
	}
	if err := c.Create(ctx, master); err != nil {
		t.Fatal(err)
	}
	// The fake client does not always generate a UID; real API servers do.
	if master.UID == "" {
		master.UID = types.UID("master-uid")
		if err := c.Update(ctx, master); err != nil {
			t.Fatal(err)
		}
	}
	r := &FwMasterReconciler{Client: c, Scheme: s}
	req := ctrl.Request{NamespacedName: types.NamespacedName{Namespace: master.Namespace, Name: master.Name}}
	if _, err := r.Reconcile(ctx, req); err != nil {
		t.Fatal(err)
	}
	child := &samplecontrollerv1.FwLet{}
	if err := c.Get(ctx, types.NamespacedName{Namespace: master.Namespace, Name: "region-a"}, child); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(child.Spec.TrustIf, master.Spec.Regions[0].TrustIf) ||
		child.Spec.UntrustIf != master.Spec.Regions[0].UntrustIf ||
		!reflect.DeepEqual(child.Spec.MgmtAddressRange, master.Spec.MgmtAddressRange) {
		t.Fatalf("unexpected child spec: %+v", child.Spec)
	}
	owner := metav1.GetControllerOf(child)
	if owner == nil || owner.UID != master.UID {
		t.Fatalf("unexpected controller owner: %+v", owner)
	}
	if err := c.Get(ctx, req.NamespacedName, master); err != nil {
		t.Fatal(err)
	}
	if len(master.Status.Regions) != 1 || !master.Status.Regions[0].Created {
		t.Fatalf("unexpected master status: %+v", master.Status)
	}
	if _, err := r.Reconcile(ctx, req); err != nil {
		t.Fatal(err)
	}
	if err := c.Get(ctx, req.NamespacedName, master); err != nil {
		t.Fatal(err)
	}
	if len(master.Status.Regions) != 1 {
		t.Fatalf("duplicate status after second reconciliation: %+v", master.Status)
	}
}
