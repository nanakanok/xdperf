package xdperf

import "github.com/takehaya/xdperf/pkg/coreelf"

func (x *Xdperf) GetBpfObjects() *coreelf.BpfObjects {
	return x.bpfobjs
}
