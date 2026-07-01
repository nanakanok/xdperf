package otg

import "fmt"

func MatchPlugin(headers []FlowHeader) (string, error) {
	sig := headerSignature(headers)
	switch sig {
	case "ethernet.ipv4.udp":
		return "simpleudp.go", nil
	case "ethernet.vlan.ipv4.udp":
		return "simpleudp.go", nil
	case "ethernet.ipv4.udp.vxlan.ethernet.ipv4.udp":
		return "vxlan.go", nil
	case "ethernet.ipv4.udp.gtpv1.ipv4.udp":
		return "gtpv1u.go", nil
	default:
		return "", fmt.Errorf("unsupported header stack: %s", sig)
	}
}

func headerSignature(headers []FlowHeader) string {
	var sig string
	for i, h := range headers {
		if i > 0 {
			sig += "."
		}
		sig += h.Choice
	}
	return sig
}

func BuildPluginConfig(flow Flow) (string, error) {
	cfg := make(map[string]interface{})

	for _, h := range flow.Packet {
		switch h.Choice {
		case "ipv4":
			if h.Ipv4 != nil {
				if h.Ipv4.Src != nil {
					cfg["src_ip"] = h.Ipv4.Src.Value
				}
				if h.Ipv4.Dst != nil {
					cfg["dst_ip"] = h.Ipv4.Dst.Value
				}
			}
		case "udp":
			if h.Udp != nil {
				if h.Udp.DstPort != nil {
					cfg["dst_port"] = h.Udp.DstPort.Value
				}
				if h.Udp.SrcPort != nil {
					cfg["src_port"] = h.Udp.SrcPort.Value
				}
			}
		case "vlan":
			if h.Vlan != nil {
				if h.Vlan.ID != nil {
					cfg["vlan_id"] = h.Vlan.ID.Value
				}
			}
		case "vxlan":
			if h.Vxlan != nil {
				if h.Vxlan.Vni != nil {
					cfg["vni"] = h.Vxlan.Vni.Value
				}
			}
		case "gtpv1":
			if h.Gtpv1 != nil {
				if h.Gtpv1.Teid != nil {
					cfg["teid"] = h.Gtpv1.Teid.Value
				}
			}
		}
	}

	if flow.Size != nil && flow.Size.Fixed > 0 {
		overhead := uint32(42) // Ethernet(14) + IPv4(20) + UDP(8)
		if flow.Size.Fixed > overhead {
			cfg["payload_size"] = flow.Size.Fixed - overhead
		}
	}

	return marshalJSON(cfg), nil
}

func marshalJSON(m map[string]interface{}) string {
	if len(m) == 0 {
		return "{}"
	}
	result := "{"
	first := true
	for k, v := range m {
		if !first {
			result += ","
		}
		first = false
		switch val := v.(type) {
		case string:
			result += fmt.Sprintf("%q:%q", k, val)
		case uint32:
			result += fmt.Sprintf("%q:%d", k, val)
		default:
			result += fmt.Sprintf("%q:%v", k, val)
		}
	}
	result += "}"
	return result
}
