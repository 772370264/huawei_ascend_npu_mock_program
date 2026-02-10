package collector

import (
	"huawei_ascend_mock_data/internal/model"
	"github.com/prometheus/client_golang/prometheus"
)

type MemoryCollector struct{}

func (c *MemoryCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- prometheus.NewDesc("npu_chip_info_total_memory", "昇腾AI处理器DDR内存总量", commonLabels, nil)
	ch <- prometheus.NewDesc("npu_chip_info_used_memory", "昇腾AI处理器DDR内存已使用量", commonLabels, nil)
	ch <- prometheus.NewDesc("npu_chip_info_hbm_total_memory", "昇腾AI处理器片上总内存", commonLabels, nil)
	ch <- prometheus.NewDesc("npu_chip_info_hbm_used_memory", "昇腾AI处理器片上内存已使用量", commonLabels, nil)
	ch <- prometheus.NewDesc("npu_chip_info_hbm_utilization", "昇腾AI处理器的片上内存利用率", commonLabels, nil)
	ch <- prometheus.NewDesc("npu_chip_info_hbm_temperature", "昇腾AI处理器片上内存的温度", commonLabels, nil)
}

func (c *MemoryCollector) Collect(ch chan<- prometheus.Metric, d *model.NPUDevice) {
	labels := []string{d.ID, d.VdieID, d.ModelName, d.PCIeBusInfo, d.ContainerName, d.Namespace, d.PodName}

	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_total_memory", "昇腾AI处理器DDR内存总量", commonLabels, nil),
		prometheus.GaugeValue, d.DDRTotalMemory, labels...,
	)
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_used_memory", "昇腾AI处理器DDR内存已使用量", commonLabels, nil),
		prometheus.GaugeValue, d.DDRUsedMemory, labels...,
	)
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_hbm_total_memory", "昇腾AI处理器片上总内存", commonLabels, nil),
		prometheus.GaugeValue, d.HBMTotalMemory, labels...,
	)
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_hbm_used_memory", "昇腾AI处理器片上内存已使用量", commonLabels, nil),
		prometheus.GaugeValue, d.HBMUsedMemory, labels...,
	)
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_hbm_utilization", "昇腾AI处理器的片上内存利用率", commonLabels, nil),
		prometheus.GaugeValue, d.HBMUtilization, labels...,
	)
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_hbm_temperature", "昇腾AI处理器片上内存的温度", commonLabels, nil),
		prometheus.GaugeValue, d.HBMTemperature, labels...,
	)
}
