package otg

type Config struct {
	Ports []Port `json:"ports,omitempty"`
	Flows []Flow `json:"flows,omitempty"`
}

type Port struct {
	Name     string `json:"name"`
	Location string `json:"location,omitempty"`
}

type Flow struct {
	Name     string       `json:"name"`
	TxRx     FlowTxRx     `json:"tx_rx"`
	Packet   []FlowHeader `json:"packet,omitempty"`
	Rate     *FlowRate    `json:"rate,omitempty"`
	Duration *FlowDuration `json:"duration,omitempty"`
	Size     *FlowSize    `json:"size,omitempty"`
}

type FlowTxRx struct {
	Choice string      `json:"choice"`
	Port   *FlowPort   `json:"port,omitempty"`
}

type FlowPort struct {
	TxName string `json:"tx_name"`
	RxName string `json:"rx_name,omitempty"`
}

type FlowHeader struct {
	Choice   string          `json:"choice"`
	Ethernet *FlowEthernet   `json:"ethernet,omitempty"`
	Ipv4     *FlowIPv4       `json:"ipv4,omitempty"`
	Udp      *FlowUDP        `json:"udp,omitempty"`
	Tcp      *FlowTCP        `json:"tcp,omitempty"`
	Vlan     *FlowVLAN       `json:"vlan,omitempty"`
	Vxlan    *FlowVXLAN      `json:"vxlan,omitempty"`
	Gtpv1    *FlowGTPv1      `json:"gtpv1,omitempty"`
}

type FlowEthernet struct {
	Dst *FlowPatternString `json:"dst,omitempty"`
	Src *FlowPatternString `json:"src,omitempty"`
}

type FlowIPv4 struct {
	Dst *FlowPatternString `json:"dst,omitempty"`
	Src *FlowPatternString `json:"src,omitempty"`
}

type FlowUDP struct {
	DstPort *FlowPatternInt `json:"dst_port,omitempty"`
	SrcPort *FlowPatternInt `json:"src_port,omitempty"`
}

type FlowTCP struct {
	DstPort *FlowPatternInt `json:"dst_port,omitempty"`
	SrcPort *FlowPatternInt `json:"src_port,omitempty"`
}

type FlowVLAN struct {
	ID       *FlowPatternInt `json:"id,omitempty"`
	Priority *FlowPatternInt `json:"priority,omitempty"`
}

type FlowVXLAN struct {
	Vni *FlowPatternInt `json:"vni,omitempty"`
}

type FlowGTPv1 struct {
	Teid *FlowPatternInt `json:"teid,omitempty"`
}

type FlowPatternString struct {
	Choice string `json:"choice,omitempty"`
	Value  string `json:"value,omitempty"`
}

type FlowPatternInt struct {
	Choice string `json:"choice,omitempty"`
	Value  uint32 `json:"value,omitempty"`
}

type FlowRate struct {
	Choice string `json:"choice,omitempty"`
	Bps    uint64 `json:"bps,omitempty"`
	Pps    uint64 `json:"pps,omitempty"`
}

type FlowDuration struct {
	Choice       string             `json:"choice,omitempty"`
	FixedSeconds *FlowFixedSeconds  `json:"fixed_seconds,omitempty"`
}

type FlowFixedSeconds struct {
	Seconds float64 `json:"seconds"`
}

type FlowSize struct {
	Choice string `json:"choice,omitempty"`
	Fixed  uint32 `json:"fixed,omitempty"`
}

type TransmitState struct {
	State string `json:"state"`
}

type MetricsRequest struct {
	Choice string              `json:"choice"`
	Port   *PortMetricsRequest `json:"port,omitempty"`
	Flow   *FlowMetricsRequest `json:"flow,omitempty"`
}

type PortMetricsRequest struct {
	PortNames []string `json:"port_names,omitempty"`
}

type FlowMetricsRequest struct {
	FlowNames []string `json:"flow_names,omitempty"`
}

type MetricsResponse struct {
	Choice      string       `json:"choice"`
	PortMetrics []PortMetric `json:"port_metrics,omitempty"`
	FlowMetrics []FlowMetric `json:"flow_metrics,omitempty"`
}

type PortMetric struct {
	Name      string `json:"name"`
	Location  string `json:"location,omitempty"`
	FramesTx  uint64 `json:"frames_tx"`
	FramesRx  uint64 `json:"frames_rx"`
	BytesTx   uint64 `json:"bytes_tx"`
	BytesRx   uint64 `json:"bytes_rx"`
	Transmit  string `json:"transmit,omitempty"`
}

type FlowMetric struct {
	Name     string `json:"name"`
	FramesTx uint64 `json:"frames_tx"`
	FramesRx uint64 `json:"frames_rx"`
	BytesTx  uint64 `json:"bytes_tx"`
	BytesRx  uint64 `json:"bytes_rx"`
	Transmit string `json:"transmit,omitempty"`
}

type Error struct {
	Code   int32    `json:"code"`
	Errors []string `json:"errors,omitempty"`
}
