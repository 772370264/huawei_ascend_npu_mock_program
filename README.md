# 华为昇腾NPU Prometheus Exporter 模拟程序

## 项目概述

基于华为昇腾AI处理器的Prometheus指标定义，创建一个Go语言实现的Prometheus Exporter模拟程序。该程序将模拟多个NPU设备，生成动态变化的指标数据，并通过HTTP `/metrics` 端点暴露给Prometheus进行采集。

## 技术栈

| 组件 | 技术选择 | 说明 |
|------|----------|------|
| 语言 | Go 1.21+ | 主要开发语言 |
| Prometheus客户端 | prometheus/client_golang | 官方Go客户端库 |
| HTTP框架 | net/http (标准库) | 简单HTTP服务 |
| 配置管理 | YAML | 配置文件格式 |
| 日志 | log/slog (标准库) | Go 1.21+ 结构化日志 |

---

## 项目结构

```
huawei_ascend_mock_data/
├── cmd/
│   └── exporter/
│       └── main.go              # 程序入口
├── internal/
│   ├── config/
│   │   └── config.go            # 配置加载
│   ├── collector/
│   │   ├── collector.go         # 主收集器
│   │   ├── network.go           # Network 类别指标
│   │   ├── npu.go               # NPU 类别指标
│   │   ├── vnpu.go              # vNPU 类别指标
│   │   ├── memory.go            # DDR/片上内存 类别指标
│   │   ├── roce.go              # RoCE 类别指标
│   │   ├── hccs.go              # HCCS 类别指标
│   │   ├── pcie.go              # PCIe 类别指标
│   │   ├── sio.go               # SIO 类别指标
│   │   └── optical.go           # 光模块 类别指标
│   ├── simulator/
│   │   └── simulator.go         # 数据模拟器
│   └── model/
│       └── npu.go               # NPU设备模型
├── configs/
│   └── config.yaml              # 配置文件
├── data/
│   └── 数据信息说明.xlsx         # 原始指标定义
├── go.mod
├── go.sum
└── README.md
```

---

## Proposed Changes

### 核心模块

#### [NEW] go.mod

Go模块定义文件，声明项目依赖：
- `github.com/prometheus/client_golang` - Prometheus客户端
- `gopkg.in/yaml.v3` - YAML配置解析

---

#### [NEW] cmd/exporter/main.go

程序入口，职责：
- 加载配置文件
- 初始化NPU设备模拟器
- 注册Prometheus收集器
- 启动HTTP服务器（默认端口 `:9401`）

---

#### [NEW] internal/config/config.go

配置管理模块：

```go
type Config struct {
    Server    ServerConfig    `yaml:"server"`
    Simulator SimulatorConfig `yaml:"simulator"`
}

type ServerConfig struct {
    Port         int    `yaml:"port"`          // HTTP端口，默认9401
    MetricsPath  string `yaml:"metricsPath"`   // 指标路径，默认/metrics
}

type SimulatorConfig struct {
    NPUCount        int      `yaml:"npuCount"`        // NPU数量
    ModelName       string   `yaml:"modelName"`       // 设备型号
    UpdateInterval  string   `yaml:"updateInterval"`  // 数据更新间隔
    ContainerNames  []string `yaml:"containerNames"`  // 模拟的容器名列表
}
```

---

#### [NEW] configs/config.yaml

默认配置文件：

```yaml
server:
  port: 9401
  metricsPath: /metrics

simulator:
  npuCount: 8                    # 模拟8个NPU
  modelName: "Atlas 910"         # 设备型号
  updateInterval: 5s             # 5秒更新一次模拟数据
  containerNames:                # 模拟的容器
    - "training-job-1"
    - "inference-service-1"
```

---

### 数据模型

#### [NEW] internal/model/npu.go

NPU设备数据模型，包含所有指标字段：

```go
type NPUDevice struct {
    // 基础标签
    ID           string  // NPU ID
    VdieID       string  // UUID
    ModelName    string  // 型号
    PCIeBusInfo  string  // PCIe信息
    SerialNumber string  // 序列号
    
    // Network 指标
    LinkSpeed     float64  // 网口速率 (MB/s)
    LinkUpNum     float64  // 网口UP次数
    BandwidthRx   float64  // 接收速率 (MB/s)
    BandwidthTx   float64  // 发送速率 (MB/s)
    LinkStatus    float64  // Link状态 (0/1)
    
    // NPU 核心指标
    HealthStatus       float64  // 健康状态 (0/1)
    NetworkStatus      float64  // 网络健康状态 (0/1)
    Power              float64  // 功耗 (W)
    Temperature        float64  // 温度 (℃)
    Voltage            float64  // 电压 (V)
    Utilization        float64  // AI Core利用率 (%)
    OverallUtilization float64  // 整体利用率 (%)
    VectorUtilization  float64  // AI Vector利用率 (%)
    AICoreFreq         float64  // AI Core频率 (MHz)
    
    // 内存指标
    DDRUsedMemory      float64  // DDR已用 (MB)
    DDRTotalMemory     float64  // DDR总量 (MB)
    HBMUsedMemory      float64  // 片上内存已用 (MB)
    HBMTotalMemory     float64  // 片上内存总量 (MB)
    HBMUtilization     float64  // 片上内存利用率 (%)
    HBMTemperature     float64  // 片上内存温度 (℃)
    HBMBandwidthUtil   float64  // 片上内存带宽利用率 (%)
    
    // RoCE 指标
    RxECNNum           float64  // 接收ECN数
    RxFCSNum           float64  // 接收FCS数
    // ... 更多RoCE指标
    
    // HCCS 指标
    HCCSProfilingTime  float64  // 采样时长
    HCCSTotalTx        float64  // 总发送带宽
    HCCSTotalRx        float64  // 总接收带宽
    // ... 更多HCCS指标
    
    // PCIe 指标
    PCIeRxPBW          float64  // 接收写带宽
    PCIeTxPBW          float64  // 发送写带宽
    // ... 更多PCIe指标
    
    // 光模块指标
    OpticalState       float64  // 在位状态
    OpticalVcc         float64  // 电压 (mV)
    OpticalTemp        float64  // 温度 (℃)
}
```

---

### 数据模拟器

#### [NEW] internal/simulator/simulator.go

数据模拟器，生成动态变化的模拟数据：

**核心功能：**
1. 初始化时创建指定数量的NPU设备
2. 后台协程定期更新模拟数据
3. 模拟真实场景的数据波动

**模拟策略：**

| 指标类型 | 模拟策略 |
|----------|----------|
| 利用率类 | 基准值 ± 随机波动（如 60% ± 20%） |
| 温度类 | 基准温度 + 负载关联波动（如 45℃ + 利用率*0.3） |
| 功耗类 | 基准功耗 + 负载关联波动 |
| 计数器类 | 单调递增 + 随机增量 |
| 状态类 | 固定值（如健康状态=1） |
| 带宽类 | 随机波动在合理范围内 |

---

### Prometheus 收集器

#### [NEW] internal/collector/collector.go

主收集器，实现 `prometheus.Collector` 接口：

```go
type NPUCollector struct {
    simulator *simulator.Simulator
    
    // 版本信息
    exporterVersion *prometheus.Desc
    
    // 子收集器
    networkCollector  *NetworkCollector
    npuCollector      *NPUCoreCollector
    vnpuCollector     *VNPUCollector
    memoryCollector   *MemoryCollector
    roceCollector     *RoCECollector
    hccsCollector     *HCCSCollector
    pcieCollector     *PCIeCollector
    sioCollector      *SIOCollector
    opticalCollector  *OpticalCollector
}
```

---

#### [NEW] internal/collector/network.go

Network类别指标收集器，包含：
- `npu_chip_link_speed` - 网口速率
- `npu_chip_link_up_num` - 网口UP次数
- `npu_chip_info_bandwidth_rx` - 接收速率
- `npu_chip_info_bandwidth_tx` - 发送速率
- `npu_chip_info_link_status` - Link状态

---

#### [NEW] internal/collector/npu.go

NPU核心指标收集器，包含：
- `machine_npu_nums` - NPU数量
- `npu_chip_info_health_status` - 健康状态
- `npu_chip_info_network_status` - 网络健康状态
- `npu_chip_info_error_code` - 错误码
- `npu_chip_info_name` - 名称和ID
- `npu_chip_info_power` - 功耗
- `npu_chip_info_temperature` - 温度
- `npu_chip_info_voltage` - 电压
- `npu_chip_info_utilization` - AI Core利用率
- `npu_chip_info_overall_utilization` - 整体利用率
- `npu_chip_info_vector_utilization` - AI Vector利用率
- `npu_chip_info_aicore_current_freq` - AI Core频率
- `npu_chip_info_serial_number` - 序列号
- `npu_chip_info_process_info` - 进程信息
- `npu_chip_info_process_info_num` - 进程数量
- `npu_container_info` - 容器信息
- `container_npu_total_memory` - 容器NPU总内存
- `container_npu_used_memory` - 容器NPU已用内存
- `container_npu_utilization` - 容器NPU利用率

---

#### [NEW] internal/collector/vnpu.go

vNPU指标收集器：
- `vnpu_pod_aicore_utilization` - vNPU AI Core利用率
- `vnpu_pod_total_memory` - vNPU总内存
- `vnpu_pod_used_memory` - vNPU已用内存

---

#### [NEW] internal/collector/memory.go

DDR和片上内存指标收集器：

**DDR内存：**
- `npu_chip_info_used_memory` - DDR已用
- `npu_chip_info_total_memory` - DDR总量

**片上内存(HBM)：**
- `npu_chip_info_hbm_used_memory` - HBM已用
- `npu_chip_info_hbm_total_memory` - HBM总量
- `npu_chip_info_hbm_utilization` - HBM利用率
- `npu_chip_info_hbm_temperature` - HBM温度
- `npu_chip_info_hbm_bandwidth_utilization` - HBM带宽利用率
- `npu_chip_info_hbm_ecc_enable_flag` - ECC使能状态
- `npu_chip_info_hbm_ecc_*` - 各种ECC错误计数

---

#### [NEW] internal/collector/roce.go

RoCE网络指标收集器：
- `npu_chip_info_rx_ecn_num` - 接收ECN数
- `npu_chip_info_rx_fcs_num` - 接收FCS数
- `npu_chip_mac_*` - MAC层各种报文统计
- `npu_chip_roce_*` - RoCE层各种报文统计

---

#### [NEW] internal/collector/hccs.go

HCCS链路指标收集器：
- `npu_chip_info_hccs_statistic_info_tx_cnt_X` - 链路发送报文数
- `npu_chip_info_hccs_statistic_info_rx_cnt_X` - 链路接收报文数
- `npu_chip_info_hccs_bandwidth_info_*` - 带宽信息
- `npu_chip_info_hccs_statistic_info_crc_err_cnt_X` - CRC错误计数

---

#### [NEW] internal/collector/pcie.go

PCIe带宽指标收集器：
- `npu_chip_info_pcie_rx_p_bw` - 接收写带宽
- `npu_chip_info_pcie_rx_np_bw` - 接收读带宽
- `npu_chip_info_pcie_rx_cpl_bw` - 接收CPL带宽
- `npu_chip_info_pcie_tx_p_bw` - 发送写带宽
- `npu_chip_info_pcie_tx_np_bw` - 发送读带宽
- `npu_chip_info_pcie_tx_cpl_bw` - 发送CPL带宽

---

#### [NEW] internal/collector/sio.go

SIO指标收集器：
- `npu_chip_info_sio_crc_tx_err_cnt` - SIO发送错包数
- `npu_chip_info_sio_crc_rx_err_cnt` - SIO接收错包数

---

#### [NEW] internal/collector/optical.go

光模块指标收集器：
- `npu_chip_optical_state` - 在位状态
- `npu_chip_optical_tx_power_X` - 发送功率
- `npu_chip_optical_rx_power_X` - 接收功率
- `npu_chip_optical_vcc` - 电压
- `npu_chip_optical_temp` - 温度

---

### 文档

#### [NEW] README.md

项目说明文档，包含：
- 项目介绍
- 快速开始
- 配置说明
- API说明
- 指标列表
- Docker部署（可选）

---

## 指标标签（Labels）

所有指标都包含以下通用标签：

| Label名称 | 说明 | 示例值 |
|-----------|------|--------|
| `id` | NPU ID | `0`, `1`, `2` |
| `vdie_id` | NPU UUID | `9010000-0000-0000-0000-000000000000` |
| `model_name` | 设备型号 | `Atlas 910` |
| `pcie_bus_info` | PCIe总线信息 | `0000:3b:00.0` |
| `container_name` | 容器名 | `training-job-1` |
| `namespace` | K8s命名空间 | `default` |
| `pod_name` | Pod名 | `training-pod-1` |

---

## 指标示例输出

```text
# HELP npu_exporter_version_info NPU Exporter版本信息
# TYPE npu_exporter_version_info gauge
npu_exporter_version_info{exporterVersion="1.0.0"} 1

# HELP machine_npu_nums 昇腾AI处理器数目
# TYPE machine_npu_nums gauge
machine_npu_nums 8

# HELP npu_chip_info_utilization 昇腾AI处理器AI Core利用率
# TYPE npu_chip_info_utilization gauge
npu_chip_info_utilization{container_name="training-job-1",id="0",model_name="Atlas 910",namespace="default",pcie_bus_info="0000:3b:00.0",pod_name="training-pod-1",vdie_id="9010000-0000-0000-0000-000000000000"} 65.3

# HELP npu_chip_info_temperature 昇腾AI处理器温度
# TYPE npu_chip_info_temperature gauge
npu_chip_info_temperature{container_name="training-job-1",id="0",model_name="Atlas 910",namespace="default",pcie_bus_info="0000:3b:00.0",pod_name="training-pod-1",vdie_id="9010000-0000-0000-0000-000000000000"} 52.5

# HELP npu_chip_info_power 昇腾AI处理器功耗
# TYPE npu_chip_info_power gauge
npu_chip_info_power{container_name="training-job-1",id="0",model_name="Atlas 910",namespace="default",pcie_bus_info="0000:3b:00.0",pod_name="training-pod-1",vdie_id="9010000-0000-0000-0000-000000000000"} 280.5

# HELP npu_chip_info_hbm_used_memory 昇腾AI处理器片上内存已使用量
# TYPE npu_chip_info_hbm_used_memory gauge
npu_chip_info_hbm_used_memory{container_name="training-job-1",id="0",model_name="Atlas 910",namespace="default",pcie_bus_info="0000:3b:00.0",pod_name="training-pod-1",vdie_id="9010000-0000-0000-0000-000000000000"} 24576
```

---

## Verification Plan

### 编译验证
```bash
cd e:\idea\workspace\huawei_ascend_mock_data
go build -o npu-exporter.exe ./cmd/exporter
```

### 运行测试
```bash
# 启动Exporter
./npu-exporter.exe -config configs/config.yaml

# 访问指标端点
curl http://localhost:9401/metrics
```

### 验证点
1. ✅ HTTP服务正常启动
2. ✅ `/metrics` 端点返回Prometheus格式数据
3. ✅ 所有Excel中定义的指标都能输出
4. ✅ 多个NPU设备的指标都能显示
5. ✅ 多次请求数据有变化（动态模拟）
6. ✅ 标签字段完整正确

---

## 开发计划

| 阶段 | 任务 | 预计时间 |
|------|------|----------|
| 1 | 项目初始化、Go模块、配置结构 | 10分钟 |
| 2 | 数据模型定义 | 10分钟 |
| 3 | 数据模拟器实现 | 20分钟 |
| 4 | Prometheus收集器实现 | 30分钟 |
| 5 | HTTP服务和主程序 | 10分钟 |
| 6 | 测试和验证 | 10分钟 |
| **总计** | | **~90分钟** |
