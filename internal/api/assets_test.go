package api

import "testing"

func TestDefaultConnectMethod(t *testing.T) {
	cases := map[string]string{
		"ssh":    "ssh_client",
		"telnet": "ssh_client",
		"rdp":    "mstsc",
		"vnc":    "vnc_client",
		"custom": "ssh_client",
	}
	for in, want := range cases {
		if got := defaultConnectMethod(in); got != want {
			t.Fatalf("defaultConnectMethod(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestPickAccountDefault(t *testing.T) {
	asset := &Asset{
		Name: "test",
		PermedAccounts: []PermedAccount{
			{ID: "1", Username: "root"},
		},
	}
	acc, err := asset.PickAccount("")
	if err != nil {
		t.Fatal(err)
	}
	if acc.Username != "root" {
		t.Fatalf("expected root, got %s", acc.Username)
	}
}
