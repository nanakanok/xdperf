package otg

import "testing"

func TestMatchPlugin(t *testing.T) {
	tests := []struct {
		name    string
		headers []FlowHeader
		want    string
		wantErr bool
	}{
		{
			name: "simple UDP",
			headers: []FlowHeader{
				{Choice: "ethernet"},
				{Choice: "ipv4"},
				{Choice: "udp"},
			},
			want: "simpleudp.go",
		},
		{
			name: "UDP with VLAN",
			headers: []FlowHeader{
				{Choice: "ethernet"},
				{Choice: "vlan"},
				{Choice: "ipv4"},
				{Choice: "udp"},
			},
			want: "simpleudp.go",
		},
		{
			name: "VXLAN",
			headers: []FlowHeader{
				{Choice: "ethernet"},
				{Choice: "ipv4"},
				{Choice: "udp"},
				{Choice: "vxlan"},
				{Choice: "ethernet"},
				{Choice: "ipv4"},
				{Choice: "udp"},
			},
			want: "vxlan.go",
		},
		{
			name: "GTPv1-U",
			headers: []FlowHeader{
				{Choice: "ethernet"},
				{Choice: "ipv4"},
				{Choice: "udp"},
				{Choice: "gtpv1"},
				{Choice: "ipv4"},
				{Choice: "udp"},
			},
			want: "gtpv1u.go",
		},
		{
			name: "unsupported TCP",
			headers: []FlowHeader{
				{Choice: "ethernet"},
				{Choice: "ipv4"},
				{Choice: "tcp"},
			},
			wantErr: true,
		},
		{
			name:    "empty headers",
			headers: []FlowHeader{},
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := MatchPlugin(tt.headers)
			if tt.wantErr {
				if err == nil {
					t.Errorf("expected error, got %q", got)
				}
				return
			}
			if err != nil {
				t.Errorf("unexpected error: %v", err)
				return
			}
			if got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestBuildPluginConfig(t *testing.T) {
	flow := Flow{
		Packet: []FlowHeader{
			{Choice: "ethernet"},
			{
				Choice: "ipv4",
				Ipv4: &FlowIPv4{
					Src: &FlowPatternString{Value: "10.0.0.1"},
					Dst: &FlowPatternString{Value: "10.0.0.2"},
				},
			},
			{
				Choice: "udp",
				Udp: &FlowUDP{
					DstPort: &FlowPatternInt{Value: 5000},
				},
			},
		},
		Size: &FlowSize{Fixed: 1400},
	}

	cfg, err := BuildPluginConfig(flow)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if cfg == "{}" {
		t.Error("expected non-empty config")
	}
	// Verify key fields are present
	for _, key := range []string{"src_ip", "dst_ip", "dst_port", "payload_size"} {
		if !containsStr(cfg, key) {
			t.Errorf("config missing key %q: %s", key, cfg)
		}
	}
}

func containsStr(s, substr string) bool {
	return len(s) > 0 && len(substr) > 0 && findSubstring(s, substr)
}

func findSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
