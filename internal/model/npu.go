package model

// NPUDevice 代表一个模拟的NPU设备及其指标数据
type NPUDevice struct {
	// 基础标签
	ID           string `json:"id"`             // NPU ID
	VdieID       string `json:"vdie_id"`        // UUID
	ModelName    string `json:"model_name"`     // 型号
	PCIeBusInfo  string `json:"pcie_bus_info"`  // PCIe信息
	SerialNumber string `json:"serial_number"` // 序列号
	Namespace    string `json:"namespace"`     // 命名空间
	PodName      string `json:"pod_name"`      // Pod名
	ContainerName string `json:"container_name"` // 容器名

	// Network 指标
	LinkSpeed     float64
	LinkUpNum     float64
	BandwidthRx   float64
	BandwidthTx   float64
	LinkStatus    float64 // 0: DOWN, 1: UP

	// NPU 核心指标
	HealthStatus       float64 // 0: 不健康, 1: 健康
	NetworkStatus      float64 // 0: 不健康, 1: 健康
	Power              float64 // 瓦特 (W)
	Temperature        float64 // 摄氏度 (℃)
	Voltage            float64 // 伏特 (V)
	Utilization        float64 // AI Core利用率 (%)
	OverallUtilization float64 // 整体利用率 (%)
	VectorUtilization  float64 // AI Vector利用率 (%)
	AICoreFreq         float64 // MHz
	ErrorCode          float64 // 错误码 (0表示无错误)
	ProcessNum         float64 // 进程数量

	// 内存指标
	DDRUsedMemory      float64 // MB
	DDRTotalMemory     float64 // MB
	HBMUsedMemory      float64 // MB
	HBMTotalMemory     float64 // MB
	HBMUtilization     float64 // %
	HBMTemperature     float64 // ℃
	HBMBandwidthUtil   float64 // %
	HBMECCEnable       float64 // 0: 未使能, 1: 使能
	HBMECCSingleError  float64
	HBMECCDoubleError  float64
	HBMECCIsolatedPages float64

	// vNPU 指标
	IsVirtual          bool
	VDevID             string
	VNPUAICoreUtil     float64
	VNPUTotalMem       float64
	VNPUUsedMem        float64

	// RoCE 指标
	RxECNNum           float64
	RxFCSNum           float64
	RoCERxAllPkt       float64
	RoCETxAllPkt       float64
	RoCERxErrPkt       float64
	RoCETxErrPkt       float64
	RoCERxCNPPkt       float64
	RoCETxCNPPkt       float64
	RoCERetryNum       float64

	// HCCS 指标
	HCCSProfilingTime  float64
	HCCSTotalTx        float64
	HCCSTotalRx        float64
	HCCSLinkTx         []float64 // 1~7
	HCCSLinkRx         []float64 // 1~7
	HCCSLinkCRC        []float64 // 1~7

	// PCIe 指标
	PCIeRxPBW          float64
	PCIeRxNPBW         float64
	PCIeRxCPLBW        float64
	PCIeTxPBW          float64
	PCIeTxNPBW         float64
	PCIeTxCPLBW        float64

	// SIO 指标
	SIOCRCExpErr       float64
	SIOCRCRxErr        float64

	// 光模块指标
	OpticalState       float64 // 0: 不在位, 1: 在位
	OpticalVcc         float64 // mV
	OpticalTemp        float64 // ℃
	OpticalTxPower     []float64 // 0~3
	OpticalRxPower     []float64 // 0~3
}
