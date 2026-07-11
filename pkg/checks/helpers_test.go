package checks

import "testing"

func TestImageRef(t *testing.T) {
	tests := []struct {
		image      string
		wantTag    string
		wantDigest bool
	}{
		{"nginx", "", false},
		{"nginx:latest", "latest", false},
		{"nginx:1.27", "1.27", false},
		{"registry.example.com:5000/app", "", false},
		{"registry.example.com:5000/app:1.2.3", "1.2.3", false},
		{"app@sha256:abc", "", true},
		{"registry.example.com:5000/app@sha256:abc", "", true},
	}
	for _, tt := range tests {
		t.Run(tt.image, func(t *testing.T) {
			tag, digest := imageRef(tt.image)
			if tag != tt.wantTag || digest != tt.wantDigest {
				t.Errorf("imageRef(%q) = (%q, %v), want (%q, %v)",
					tt.image, tag, digest, tt.wantTag, tt.wantDigest)
			}
		})
	}
}

func TestEffectiveReplicas(t *testing.T) {
	target := newTarget(goodDeployment())
	if got := effectiveReplicas(target); got != 3 {
		t.Errorf("effectiveReplicas = %d, want 3", got)
	}
	target.Deployment.Spec.Replicas = nil
	if got := effectiveReplicas(target); got != 1 {
		t.Errorf("effectiveReplicas with nil spec.replicas = %d, want 1", got)
	}
	target.HPA = testHPA(4)
	if got := effectiveReplicas(target); got != 4 {
		t.Errorf("effectiveReplicas with HPA = %d, want 4", got)
	}
}
