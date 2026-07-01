package otg

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/cilium/ebpf"
	"github.com/takehaya/xdperf/pkg/coreelf"
	"github.com/takehaya/xdperf/pkg/xdperf"
	"go.uber.org/zap"
)

type FlowInstance struct {
	Flow   Flow
	Engine *xdperf.Xdperf
	Cancel context.CancelFunc
	Done   chan struct{}

	TxPackets uint64
	TxBytes   uint64
	RxPackets uint64
	RxBytes   uint64
}

type Controller struct {
	mu        sync.RWMutex
	logger    *zap.Logger
	config    *Config
	flows     map[string]*FlowInstance
	portMap   map[string]string // port name → interface name
	transmit  bool
}

func NewController(logger *zap.Logger) *Controller {
	return &Controller{
		logger:  logger,
		flows:   make(map[string]*FlowInstance),
		portMap: make(map[string]string),
	}
}

func (c *Controller) SetConfig(cfg Config) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.transmit {
		return fmt.Errorf("cannot set config while transmitting")
	}

	c.stopAllFlowsLocked()

	portMap := make(map[string]string)
	for _, p := range cfg.Ports {
		if p.Location == "" {
			return fmt.Errorf("port %q has no location", p.Name)
		}
		portMap[p.Name] = p.Location
	}

	usedPorts := make(map[string]string) // interface → flow name
	for _, f := range cfg.Flows {
		if f.TxRx.Choice != "port" || f.TxRx.Port == nil {
			return fmt.Errorf("flow %q: only port-based tx_rx is supported", f.Name)
		}
		iface, ok := portMap[f.TxRx.Port.TxName]
		if !ok {
			return fmt.Errorf("flow %q references unknown port %q", f.Name, f.TxRx.Port.TxName)
		}
		if existing, taken := usedPorts[iface]; taken {
			return fmt.Errorf("flow %q and %q both use port %q (interface %s): only 1 flow per port is supported",
				f.Name, existing, f.TxRx.Port.TxName, iface)
		}
		usedPorts[iface] = f.Name

		if _, err := MatchPlugin(f.Packet); err != nil {
			return fmt.Errorf("flow %q: %w", f.Name, err)
		}
	}

	c.config = &cfg
	c.portMap = portMap
	c.flows = make(map[string]*FlowInstance)
	return nil
}

func (c *Controller) SetTransmitState(state string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	switch state {
	case "start":
		return c.startFlows()
	case "stop":
		c.stopAllFlowsLocked()
		c.transmit = false
		return nil
	default:
		return fmt.Errorf("unknown transmit state: %s", state)
	}
}

func (c *Controller) startFlows() error {
	if c.config == nil {
		return fmt.Errorf("no config set")
	}
	if c.transmit {
		c.stopAllFlowsLocked()
	}

	for _, f := range c.config.Flows {
		if err := c.startFlow(f); err != nil {
			c.stopAllFlowsLocked()
			return fmt.Errorf("failed to start flow %q: %w", f.Name, err)
		}
	}
	c.transmit = true
	return nil
}

func (c *Controller) startFlow(f Flow) error {
	pluginName, err := MatchPlugin(f.Packet)
	if err != nil {
		return err
	}

	pluginCfg, err := BuildPluginConfig(f)
	if err != nil {
		return fmt.Errorf("building plugin config: %w", err)
	}

	iface := c.portMap[f.TxRx.Port.TxName]

	var pps uint64
	if f.Rate != nil {
		switch f.Rate.Choice {
		case "pps":
			pps = f.Rate.Pps
		case "bps":
			pktSize := uint64(1400)
			if f.Size != nil && f.Size.Fixed > 0 {
				pktSize = uint64(f.Size.Fixed)
			}
			if pktSize > 0 {
				pps = f.Rate.Bps / (pktSize * 8)
			}
		}
	}

	var duration time.Duration
	if f.Duration != nil && f.Duration.Choice == "fixed_seconds" && f.Duration.FixedSeconds != nil {
		duration = time.Duration(f.Duration.FixedSeconds.Seconds * float64(time.Second))
	}

	var count uint64
	if pps > 0 && duration > 0 {
		count = uint64(float64(pps) * duration.Seconds())
	} else if duration > 0 {
		count = 1000000
	} else {
		count = 1000000
	}

	cfg := xdperf.Config{
		PluginName:   pluginName,
		PluginPath:   "/usr/local/share/xdperf/plugins",
		PluginConfig: pluginCfg,
		Sender:       true,
		Device:       iface,
		Parallelism:  1,
		Count:        count,
		PPS:          pps,
		Duration:     duration,
	}
	cfg.Normalize()

	engine, err := xdperf.NewXdperf(cfg)
	if err != nil {
		return fmt.Errorf("creating xdperf instance: %w", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	fi := &FlowInstance{
		Flow:   f,
		Engine: engine,
		Cancel: cancel,
		Done:   done,
	}
	c.flows[f.Name] = fi

	go func() {
		defer close(done)
		defer engine.Close()
		if err := engine.StartClient(ctx); err != nil {
			c.logger.Error("flow finished with error", zap.String("flow", f.Name), zap.Error(err))
		}
		c.collectFlowStats(fi)
	}()

	return nil
}

func (c *Controller) collectFlowStats(fi *FlowInstance) {
	if fi.Engine == nil {
		return
	}

	possibleCPUs := ebpf.MustPossibleCPU()
	recs := make([]coreelf.BpfDatarec, possibleCPUs)

	bpfObjs := fi.Engine.GetBpfObjects()
	if bpfObjs == nil || bpfObjs.TxStatsMap == nil {
		return
	}

	var key uint32
	if err := bpfObjs.TxStatsMap.Lookup(&key, &recs); err != nil {
		return
	}
	for _, rec := range recs {
		fi.TxPackets += rec.Packets
		fi.TxBytes += rec.Bytes
	}
}

func (c *Controller) stopAllFlowsLocked() {
	for _, fi := range c.flows {
		fi.Cancel()
		<-fi.Done
	}
}

func (c *Controller) GetMetrics(req MetricsRequest) MetricsResponse {
	c.mu.RLock()
	defer c.mu.RUnlock()

	switch req.Choice {
	case "port":
		return c.getPortMetrics(req.Port)
	case "flow":
		return c.getFlowMetrics(req.Flow)
	default:
		return MetricsResponse{Choice: req.Choice}
	}
}

func (c *Controller) getPortMetrics(req *PortMetricsRequest) MetricsResponse {
	resp := MetricsResponse{Choice: "port_metrics"}
	if c.config == nil {
		return resp
	}

	for _, p := range c.config.Ports {
		if req != nil && len(req.PortNames) > 0 && !contains(req.PortNames, p.Name) {
			continue
		}
		pm := PortMetric{
			Name:     p.Name,
			Location: p.Location,
		}
		transmitState := "stopped"
		for _, fi := range c.flows {
			if fi.Flow.TxRx.Port != nil && fi.Flow.TxRx.Port.TxName == p.Name {
				pm.FramesTx += fi.TxPackets
				pm.BytesTx += fi.TxBytes
				select {
				case <-fi.Done:
				default:
					transmitState = "started"
				}
			}
			if fi.Flow.TxRx.Port != nil && fi.Flow.TxRx.Port.RxName == p.Name {
				pm.FramesRx += fi.RxPackets
				pm.BytesRx += fi.RxBytes
			}
		}
		pm.Transmit = transmitState
		resp.PortMetrics = append(resp.PortMetrics, pm)
	}
	return resp
}

func (c *Controller) getFlowMetrics(req *FlowMetricsRequest) MetricsResponse {
	resp := MetricsResponse{Choice: "flow_metrics"}
	for name, fi := range c.flows {
		if req != nil && len(req.FlowNames) > 0 && !contains(req.FlowNames, name) {
			continue
		}
		transmitState := "stopped"
		select {
		case <-fi.Done:
		default:
			transmitState = "started"
		}
		resp.FlowMetrics = append(resp.FlowMetrics, FlowMetric{
			Name:     name,
			FramesTx: fi.TxPackets,
			BytesTx:  fi.TxBytes,
			FramesRx: fi.RxPackets,
			BytesRx:  fi.RxBytes,
			Transmit: transmitState,
		})
	}
	return resp
}

func (c *Controller) GetConfig() *Config {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.config
}

func contains(ss []string, s string) bool {
	for _, v := range ss {
		if v == s {
			return true
		}
	}
	return false
}
