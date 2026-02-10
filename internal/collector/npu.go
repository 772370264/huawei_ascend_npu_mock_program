package collector

import (
	"huawei_ascend_mock_data/internal/model"
	"github.com/prometheus/client_golang/prometheus"
)

var commonLabels = []string{"id", "vdie_id", "model_name", "pcie_bus_info", "container_name", "namespace", "pod_name"}

type NPUCoreCollector struct{}

func (c *NPUCoreCollector) Describe(ch chan<- *prometheus.Desc) {
	ch <- prometheus.NewDesc("machine_npu_nums", "昇腾AI处理器数目", nil, nil)
	ch <- prometheus.NewDesc("npu_chip_info_health_status", "昇腾AI处理器健康状态", commonLabels, nil)
	ch <- prometheus.NewDesc("npu_chip_info_power", "昇腾AI处理器功耗", commonLabels, nil)
	ch <- prometheus.NewDesc("npu_chip_info_temperature", "昇腾AI处理器温度", commonLabels, nil)
	ch <- prometheus.NewDesc("npu_chip_info_utilization", "昇腾AI处理器AI Core利用率", commonLabels, nil)
	ch <- prometheus.NewDesc("npu_chip_info_overall_utilization", "昇腾AI处理器整体利用率", commonLabels, nil)
	ch <- prometheus.NewDesc("npu_chip_info_voltage", "昇腾AI处理器电压", commonLabels, nil)
}

func (c *NPUCoreCollector) Collect(ch chan<- prometheus.Metric, d *model.NPUDevice) {
	labels := []string{d.ID, d.VdieID, d.ModelName, d.PCIeBusInfo, d.ContainerName, d.Namespace, d.PodName}
	
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_health_status", "昇腾AI处理器健康状态", commonLabels, nil),
		prometheus.GaugeValue, d.HealthStatus, labels...,
	)
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_power", "昇腾AI处理器功耗", commonLabels, nil),
		prometheus.GaugeValue, d.Power, labels...,
	)
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_temperature", "昇腾AI处理器温度", commonLabels, nil),
		prometheus.GaugeValue, d.Temperature, labels...,
	)
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_utilization", "昇腾AI处理器AI Core利用率", commonLabels, nil),
		prometheus.GaugeValue, d.Utilization, labels...,
	)
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_overall_utilization", "昇腾AI处理器整体利用率", commonLabels, nil),
		prometheus.GaugeValue, d.OverallUtilization, labels...,
	)
	ch <- prometheus.MustNewConstMetric(
		prometheus.NewDesc("npu_chip_info_voltage", "昇腾AI处理器电压", commonLabels, nil),
		prometheus.GaugeValue, d.Voltage, labels...,
	)
}
