package collector

import (
	"huawei_ascend_mock_data/internal/simulator"
	"github.com/prometheus/client_golang/prometheus"
)

type NPUCollector struct {
	simulator *simulator.Simulator
	
	// Exporter版本信息
	versionDesc *prometheus.Desc

	// 子收集器组件
	npuCore    *NPUCoreCollector
	network    *NetworkCollector
	memory     *MemoryCollector
	hccs       *HCCSCollector
	pcie       *PCIeCollector
	roce       *RoCECollector
	vnpu       *VNPUCollector
	optical    *OpticalCollector
}

func NewNPUCollector(s *simulator.Simulator) *NPUCollector {
	return &NPUCollector{
		simulator: s,
		versionDesc: prometheus.NewDesc(
			"npu_exporter_version_info",
			"NPU Exporter版本信息",
			[]string{"exporterVersion"}, nil,
		),
		npuCore:    &NPUCoreCollector{},
		network:    &NetworkCollector{},
		memory:     &MemoryCollector{},
		hccs:       &HCCSCollector{},
		pcie:       &PCIeCollector{},
		roce:       &RoCECollector{},
		vnpu:       &VNPUCollector{},
		optical:    &OpticalCollector{},
	}
}

func (c *NPUCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- c.versionDesc
	c.npuCore.Describe(ch)
	c.network.Describe(ch)
	c.memory.Describe(ch)
	c.hccs.Describe(ch)
	c.pcie.Describe(ch)
	c.roce.Describe(ch)
	c.vnpu.Describe(ch)
	c.optical.Describe(ch)
}

func (c *NPUCollector) Collect(ch chan<- prometheus.Metric) {
	ch <- prometheus.MustNewConstMetric(c.versionDesc, prometheus.GaugeValue, 1, "1.0.0")
	
	devices := c.simulator.GetDevices()
	for _, d := range devices {
		c.npuCore.Collect(ch, d)
		c.network.Collect(ch, d)
		c.memory.Collect(ch, d)
		c.hccs.Collect(ch, d)
		c.pcie.Collect(ch, d)
		c.roce.Collect(ch, d)
		c.vnpu.Collect(ch, d)
		c.optical.Collect(ch, d)
	}
}
