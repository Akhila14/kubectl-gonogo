package cli

import (
	"bytes"
	"strings"
	"testing"

	"github.com/akhila14/kubectl-gonogo/pkg/checks"
)

func TestParseDeploymentArg(t *testing.T) {
	tests := []struct {
		arg     string
		want    string
		wantErr bool
	}{
		{arg: "payments-api", want: "payments-api"},
		{arg: "deploy/payments-api", want: "payments-api"},
		{arg: "deployment/payments-api", want: "payments-api"},
		{arg: "deployments/payments-api", want: "payments-api"},
		{arg: "deployment.apps/payments-api", want: "payments-api"},
		{arg: "Deploy/payments-api", want: "payments-api"},
		{arg: "statefulset/payments-api", wantErr: true},
		{arg: "deploy/", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.arg, func(t *testing.T) {
			got, err := parseDeploymentArg(tt.arg)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("parseDeploymentArg(%q) succeeded, want error", tt.arg)
				}
				return
			}
			if err != nil {
				t.Fatalf("parseDeploymentArg(%q): %v", tt.arg, err)
			}
			if got != tt.want {
				t.Errorf("parseDeploymentArg(%q) = %q, want %q", tt.arg, got, tt.want)
			}
		})
	}
}

func TestParseMinSeverity(t *testing.T) {
	if block, err := parseMinSeverity("fail"); err != nil || block {
		t.Errorf("parseMinSeverity(fail) = (%v, %v), want (false, nil)", block, err)
	}
	if block, err := parseMinSeverity("warn"); err != nil || !block {
		t.Errorf("parseMinSeverity(warn) = (%v, %v), want (true, nil)", block, err)
	}
	if _, err := parseMinSeverity("info"); err == nil {
		t.Error("parseMinSeverity(info) succeeded, want error")
	}
}

func TestChecksCommand(t *testing.T) {
	root := NewRootCmd("test")
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetArgs([]string{"checks"})
	if err := root.Execute(); err != nil {
		t.Fatalf("checks command: %v", err)
	}
	out := buf.String()
	for _, c := range checks.All() {
		if !strings.Contains(out, c.ID()) {
			t.Errorf("`checks` output missing %q", c.ID())
		}
	}
}

func TestHelpIsClean(t *testing.T) {
	root := NewRootCmd("test")
	var buf bytes.Buffer
	root.SetOut(&buf)
	root.SetArgs([]string{"--help"})
	if err := root.Execute(); err != nil {
		t.Fatalf("--help: %v", err)
	}
	out := buf.String()
	for _, want := range []string{"GO / NO-GO", "gate", "audit", "checks", "--min-severity", "--skip", "--only", "--ci", "--config"} {
		if !strings.Contains(out, want) {
			t.Errorf("--help output missing %q", want)
		}
	}
}

func TestGateAndAuditCommandsExist(t *testing.T) {
	root := NewRootCmd("test")
	for _, name := range []string{"gate", "audit", "checks"} {
		found := false
		for _, sub := range root.Commands() {
			if sub.Name() == name {
				found = true
			}
		}
		if !found {
			t.Errorf("root command is missing subcommand %q", name)
		}
	}
}
