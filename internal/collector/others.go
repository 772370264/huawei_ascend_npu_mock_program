package collector

import (
	"fmt"
	"huawei_ascend_mock_data/internal/model"
	"github.com/prometheus/client_golang/prometheus"
)

// NetworkCollector
type NetworkCollector struct{}
func (c *NetworkCollector) Describe(ch chan<- *prometheus.Desc) {}
func (c *NetworkCollector) Collect(ch chan<- prometheus.Metric, d *model.NPUDevice) {
	labels := []string{d.ID, d.VdieID, d.ModelName, d.PCIeBusInfo, d.ContainerName, d.Namespace, d.PodName}
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_bandwidth_rx", "昇腾AI处理器网口实时接收速率", commonLabels, nil),
		prometheus.GaugeValue, d.BandwidthRx, labels...,
	)
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_bandwidth_tx", "昇腾AI处理器网口实时发送速率", commonLabels, nil),
		prometheus.GaugeValue, d.BandwidthTx, labels...,
	)
}

// HCCSCollector
type HCCSCollector struct{}
func (c *HCCSCollector) Describe(ch chan<- *prometheus.Desc) {}
func (c *HCCSCollector) Collect(ch chan<- prometheus.Metric, d *model.NPUDevice) {
	labels := []string{d.ID, d.VdieID, d.ModelName, d.PCIeBusInfo, d.ContainerName, d.Namespace, d.PodName}
	for i := 1; i <= 7; i++ {
		ch <- prometheus.MustNewConstMetric(
			prometheus.NewDesc(fmt.Sprintf("npu_chip_info_hccs_bandwidth_info_tx_%d", i), "HCCS单链路发送数据带宽", commonLabels, nil),
			prometheus.GaugeValue, d.HCCSLinkTx[i], labels...,
		)
	}
}

// PCIeCollector
type PCIeCollector struct{}
func (c *PCIeCollector) Describe(ch chan<- *prometheus.Desc) {}
func (c *PCIeCollector) Collect(ch chan<- prometheus.Metric, d *model.NPUDevice) {
	labels := []string{d.ID, d.VdieID, d.ModelName, d.PCIeBusInfo, d.ContainerName, d.Namespace, d.PodName}
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_pcie_rx_p_bw", "昇腾AI处理器接收远端写的PCIe带宽", commonLabels, nil),
		prometheus.GaugeValue, d.PCIeRxPBW, labels...,
	)
}

// RoCECollector
type RoCECollector struct{}
func (c *RoCECollector) Describe(ch chan<- *prometheus.Desc) {}
func (c *RoCECollector) Collect(ch chan<- prometheus.Metric, d *model.NPUDevice) {
	labels := []string{d.ID, d.VdieID, d.ModelName, d.PCIeBusInfo, d.ContainerName, d.Namespace, d.PodName}
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_roce_rx_all_pkt_num", "RoCE接收的总报文数", commonLabels, nil),
		prometheus.CounterValue, d.RoCERxAllPkt, labels...,
	)
}

// VNPUCollector
type VNPUCollector struct{}
func (c *VNPUCollector) Describe(ch chan<- *prometheus.Desc) {}
func (c *VNPUCollector) Collect(ch chan<- prometheus.Metric, d *model.NPUDevice) {}

// OpticalCollector
type OpticalCollector struct{}
func (c *OpticalCollector) Describe(ch chan<- *prometheus.Desc) {}
func (c *OpticalCollector) Collect(ch chan<- prometheus.Metric, d *model.NPUDevice) {
	labels := []string{d.ID, d.VdieID, d.ModelName, d.PCIeBusInfo, d.ContainerName, d.Namespace, d.PodName}
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_optical_temp", "光模块温度", commonLabels, nil),
		prometheus.GaugeValue, d.OpticalTemp, labels...,
	)
}

// SIOCollector
type SIOCollector struct{}
func (c *SIOCollector) Describe(ch chan<- *prometheus.Desc) {}
func (c *SIOCollector) Collect(ch chan<- prometheus.Metric, d *model.NPUDevice) {}
