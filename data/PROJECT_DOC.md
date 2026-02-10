# 华为昇腾NPU Prometheus Exporter 模拟程序项目文档

## 1. 项目概览
本程序是一个使用 Go 语言编写的 Prometheus Exporter 模拟器，旨在模拟华为昇腾 AI 处理器（NPU）的各种运行指标。它能够根据 Excel 中的定义，生成动态变化的模拟数据，并通过 HTTP `/metrics` 端点暴露给 Prometheus 监控系统。

## 2. 核心功能
- **Go 语言实现**：使用官方 `prometheus/client_golang` 库，符合生产级标准。
- **动态模拟**：模拟 NPU 的利用率、温度、功耗、内存使用记录、RoCE 网络数据等，数据随时间动态波动。
- **多设备支持**：通过配置可模拟任意数量的 NPU 设备（默认为 8 个）。
- **完整标签**：每个指标都包含 `id`, `vdie_id`, `model_name`, `pcie_bus_info`, `container_name`, `namespace`, `pod_name` 等丰富标签。
- **独立服务**：自带 HTTP 服务，默认端口 `9401`。

## 3. 安装与运行

### 3.1 环境要求
- Go 1.21 或更高版本
- Git（用于拉取依赖）

### 3.2 编译
```bash
go mod tidy
go build -o npu-exporter.exe ./cmd/exporter
```

### 3.3 服务管理 (启停)

**启动服务：**
```bash
# 使用源码直接运行 (推荐调试使用)
go run ./cmd/exporter/main.go

# 使用已编译的程序运行
./npu-exporter.exe

# 指定配置文件运行
./npu-exporter.exe -config configs/config.yaml
```

**停止服务：**
- 在终端界面按下 `Ctrl + C` 即可正常停止服务。
- 如果服务在后台运行，可以通过查找进程并杀死：
  ```bash
  # Windows (CMD)
  taskkill /F /IM npu-exporter.exe
  
  # Linux/Git Bash
  pkill npu-exporter
  ```

### 3.4 部署到 Linux

由于 Go 语言支持强大的交叉编译，你可以在 Windows 上直接编译出 Linux 可执行文件。

**1. 在 Windows 上交叉编译：**
```bash
# PowerShell 环境
$env:GOOS="linux"; $env:GOARCH="amd64"; go build -o npu-exporter-linux ./cmd/exporter

# CMD 环境
set GOOS=linux && set GOARCH=amd64 && go build -o npu-exporter-linux ./cmd/exporter
```

**2. 传输文件：**
将生成的 `npu-exporter-linux` 和 `configs/config.yaml` 复制到 Linux 服务器的同一目录下。

**3. 在 Linux 上运行：**
```bash
# 给予执行权限
chmod +x npu-exporter-linux

# 直接运行
./npu-exporter-linux -config config.yaml

# 后台持续运行 (推荐)
nohup ./npu-exporter-linux -config config.yaml > output.log 2>&1 &
```

## 4. 配置说明 (`configs/config.yaml`)

| 配置项 | 说明 | 默认值 |
|--------|------|--------|
| `server.port` | HTTP 服务监听端口 | 9401 |
| `server.metricsPath` | 指标暴露路径 | /metrics |
| `simulator.npuCount` | 模拟的 NPU 数量 | 8 |
| `simulator.modelName` | 设备型号标签 | Atlas 910 |
| `simulator.updateInterval` | 模拟数据更新频率 | 5s |
| `simulator.containerNames` | 模拟的容器名列表 | 见配置文件 |

## 5. 指标类别
程序实现了以下类别的核心指标：
1. **NPU Core**: 健康状态、功耗、温度、电压、利用率等。
2. **Network**: 网口实时接收/发送速率。
3. **Memory**: DDR 和 HBM 的总量、已用量及利用率。
4. **RoCE**: RoCE 接收总报文数等。
5. **HCCS**: 单链路发送/接收带宽。
6. **PCIe**: PCIe 接收/发送带宽。
7. **Optical**: 光模块温度、状态等。

## 6. 验证方式
访问 `http://localhost:9401/metrics` 可以看到 Prometheus 格式的指标输出。

示例输出：
```text
npu_chip_info_utilization{container_name="training-job-0",id="0",...} 65.3
npu_chip_info_temperature{container_name="training-job-0",id="0",...} 58.5
```

## 7. 项目结构
- `cmd/exporter`: 程序入口。
- `internal/model`: 数据模型定义。
- `internal/config`: 配置管理逻辑。
- `internal/simulator`: 核心模拟逻辑。
- `internal/collector`: Prometheus 收集器实现。
- `configs`: 默认配置文件。

## 8. 可视化 (Grafana - Premium UI)
项目中提供了一个**完全重构**的 Premium 风监控大盘：`data/grafana_npu_dashboard.json`。

**核心改进：**
- **全节点横向对比**：无需在下拉框切换，通过颜色区分直接对比 NPU-0 到 NPU-7 的所有指标。
- **高级视觉特效**：采用平滑曲线、透明渐变填充、圆环仪表盘以及集群健康度矩阵。
- **动态布局**：提供利用率趋势、内存堆叠分布、功耗波动以及实时带宽对比。
