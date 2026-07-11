package checks

import (
	"testing"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/utils/ptr"
)

func TestSADefault(t *testing.T) {
	defaultSA := func(automount *bool) *corev1.ServiceAccount {
		return &corev1.ServiceAccount{
			ObjectMeta:                   metav1.ObjectMeta{Name: "default", Namespace: "prod"},
			AutomountServiceAccountToken: automount,
		}
	}

	tests := []struct {
		name       string
		mutate     func(*Target)
		wantStatus Status
		wantIn     string
	}{
		{
			name:       "dedicated ServiceAccount passes",
			mutate:     func(*Target) {},
			wantStatus: StatusPass,
			wantIn:     `"payments-api"`,
		},
		{
			name: "default SA with automount warns",
			mutate: func(tg *Target) {
				podSpec(tg).ServiceAccountName = "default"
				tg.ServiceAccount = defaultSA(nil)
			},
			wantStatus: StatusWarn,
			wantIn:     "default ServiceAccount",
		},
		{
			name: "empty SA name means default and warns",
			mutate: func(tg *Target) {
				podSpec(tg).ServiceAccountName = ""
				tg.ServiceAccount = defaultSA(nil)
			},
			wantStatus: StatusWarn,
		},
		{
			name: "automount disabled on pod spec passes",
			mutate: func(tg *Target) {
				podSpec(tg).ServiceAccountName = "default"
				podSpec(tg).AutomountServiceAccountToken = ptr.To(false)
				tg.ServiceAccount = defaultSA(nil)
			},
			wantStatus: StatusPass,
			wantIn:     "pod spec",
		},
		{
			name: "automount disabled on the ServiceAccount passes",
			mutate: func(tg *Target) {
				podSpec(tg).ServiceAccountName = "default"
				tg.ServiceAccount = defaultSA(ptr.To(false))
			},
			wantStatus: StatusPass,
			wantIn:     "ServiceAccount",
		},
		{
			name: "unreadable ServiceAccount errs toward warning",
			mutate: func(tg *Target) {
				podSpec(tg).ServiceAccountName = "default"
				tg.ServiceAccount = nil
			},
			wantStatus: StatusWarn,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			target := newTarget(goodDeployment())
			tt.mutate(target)
			res := runCheck(t, SADefault{}, target)
			assertResult(t, res, tt.wantStatus, tt.wantIn)
		})
	}
}
