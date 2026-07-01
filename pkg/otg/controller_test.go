package otg

import (
	"testing"

	"go.uber.org/zap"
)

func TestSetConfig_Valid(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	c := NewController(logger)

	cfg := Config{
		Ports: []Port{
			{Name: "p1", Location: "eth1"},
			{Name: "p2", Location: "eth2"},
		},
		Flows: []Flow{
			{
				Name: "f1",
				TxRx: FlowTxRx{
					Choice: "port",
					Port:   &FlowPort{TxName: "p1", RxName: "p2"},
				},
				Packet: []FlowHeader{
					{Choice: "ethernet"},
					{Choice: "ipv4"},
					{Choice: "udp"},
				},
			},
		},
	}

	if err := c.SetConfig(cfg); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	got := c.GetConfig()
	if got == nil {
		t.Fatal("config is nil")
	}
	if len(got.Ports) != 2 {
		t.Errorf("expected 2 ports, got %d", len(got.Ports))
	}
	if len(got.Flows) != 1 {
		t.Errorf("expected 1 flow, got %d", len(got.Flows))
	}
}

func TestSetConfig_DuplicatePort(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	c := NewController(logger)

	cfg := Config{
		Ports: []Port{
			{Name: "p1", Location: "eth1"},
		},
		Flows: []Flow{
			{
				Name: "f1",
				TxRx: FlowTxRx{
					Choice: "port",
					Port:   &FlowPort{TxName: "p1"},
				},
				Packet: []FlowHeader{
					{Choice: "ethernet"},
					{Choice: "ipv4"},
					{Choice: "udp"},
				},
			},
			{
				Name: "f2",
				TxRx: FlowTxRx{
					Choice: "port",
					Port:   &FlowPort{TxName: "p1"},
				},
				Packet: []FlowHeader{
					{Choice: "ethernet"},
					{Choice: "ipv4"},
					{Choice: "udp"},
				},
			},
		},
	}

	err := c.SetConfig(cfg)
	if err == nil {
		t.Fatal("expected error for duplicate port usage")
	}
}

func TestSetConfig_UnknownPort(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	c := NewController(logger)

	cfg := Config{
		Ports: []Port{
			{Name: "p1", Location: "eth1"},
		},
		Flows: []Flow{
			{
				Name: "f1",
				TxRx: FlowTxRx{
					Choice: "port",
					Port:   &FlowPort{TxName: "p_nonexistent"},
				},
				Packet: []FlowHeader{
					{Choice: "ethernet"},
					{Choice: "ipv4"},
					{Choice: "udp"},
				},
			},
		},
	}

	err := c.SetConfig(cfg)
	if err == nil {
		t.Fatal("expected error for unknown port reference")
	}
}

func TestSetConfig_UnsupportedHeaders(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	c := NewController(logger)

	cfg := Config{
		Ports: []Port{
			{Name: "p1", Location: "eth1"},
		},
		Flows: []Flow{
			{
				Name: "f1",
				TxRx: FlowTxRx{
					Choice: "port",
					Port:   &FlowPort{TxName: "p1"},
				},
				Packet: []FlowHeader{
					{Choice: "ethernet"},
					{Choice: "ipv4"},
					{Choice: "tcp"},
				},
			},
		},
	}

	err := c.SetConfig(cfg)
	if err == nil {
		t.Fatal("expected error for unsupported header stack")
	}
}

func TestSetConfig_NoLocation(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	c := NewController(logger)

	cfg := Config{
		Ports: []Port{
			{Name: "p1"},
		},
		Flows: []Flow{},
	}

	err := c.SetConfig(cfg)
	if err == nil {
		t.Fatal("expected error for port without location")
	}
}

func TestGetMetrics_Empty(t *testing.T) {
	logger, _ := zap.NewDevelopment()
	c := NewController(logger)

	resp := c.GetMetrics(MetricsRequest{Choice: "port"})
	if resp.Choice != "port_metrics" {
		t.Errorf("expected choice port_metrics, got %s", resp.Choice)
	}
}
