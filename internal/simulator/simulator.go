package simulator

import (
	"fmt"
	"math/rand"
	"sync"
	"time"

	"huawei_ascend_mock_data/internal/config"
	"huawei_ascend_mock_data/internal/model"
)

type Simulator struct {
	devices []*model.NPUDevice
	mu      sync.RWMutex
	cfg     *config.SimulatorConfig
}

func NewSimulator(cfg *config.SimulatorConfig) *Simulator {
	s := &Simulator{
		devices: make([]*model.NPUDevice, cfg.NPUCount),
		cfg:     cfg,
	}

	for i := 0; i < cfg.NPUCount; i++ {
		contName := ""
		if len(cfg.ContainerNames) > i {
			contName = cfg.ContainerNames[i]
		} else if len(cfg.ContainerNames) > 0 {
			contName = cfg.ContainerNames[0]
		}

		s.devices[i] = &model.NPUDevice{
			ID:           fmt.Sprintf("%d", i),
			VdieID:       fmt.Sprintf("9010000-0000-0000-0000-00000000000%d", i),
			ModelName:    cfg.ModelName,
			PCIeBusInfo:  fmt.Sprintf("0000:%02x:00.0", 0x3b+i),
			SerialNumber: fmt.Sprintf("SN-ASCEND-%04d", i),
			Namespace:    cfg.Namespace,
			PodName:      fmt.Sprintf("pod-%s-%d", contName, i),
			ContainerName: contName,
			
			// 固定初值
			DDRTotalMemory: 32768,
			HBMTotalMemory: 32768,
			HBMECCEnable:   1,
			OpticalState:   1,
			HealthStatus:   1,
			NetworkStatus:  1,
			AICoreFreq:     1000,
			
			HCCSLinkTx:     make([]float64, 8), // 0 is unused or placeholder
			HCCSLinkRx:     make([]float64, 8),
			HCCSLinkCRC:    make([]float64, 8),
			OpticalTxPower: make([]float64, 4),
			OpticalRxPower: make([]float64, 4),
		}
	}
	s.updateAll()
	return s
}

func (s *Simulator) Start() {
	dur, _ := time.ParseDuration(s.cfg.UpdateInterval)
	if dur == 0 {
		dur = 5 * time.Second
	}
	ticker := time.NewTicker(dur)
	go func() {
		for range ticker.C {
			s.updateAll()
		}
	}()
}

func (s *Simulator) GetDevices() []*model.NPUDevice {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.devices
}

func (s *Simulator) updateAll() {
	s.mu.Lock()
	defer s.mu.Unlock()

	for _, d := range s.devices {
		// 1. 利用率类 (波动模拟)
		d.Utilization = clamp(40+rand.Float64()*40, 0, 100)
		d.OverallUtilization = d.Utilization * 0.95
		d.VectorUtilization = d.Utilization * 0.3
		d.HBMUtilization = clamp(50+rand.Float64()*30, 0, 100)

		// 2. 温度与利用率正相关
		d.Temperature = 40 + (d.Utilization * 0.3) + rand.Float64()*2
		d.HBMTemperature = d.Temperature - 5 + rand.Float64()*2

		// 3. 功耗正相关
		d.Power = 100 + (d.Utilization * 2.5) + rand.Float64()*10

		// 4. 内存模拟
		d.HBMUsedMemory = (d.HBMUtilization / 100.0) * d.HBMTotalMemory
		d.DDRUsedMemory = (d.Utilization / 100.0) * d.DDRTotalMemory

		// 5. 网络带宽模拟 (MB/s)
		d.BandwidthRx = rand.Float64() * 5000
		d.BandwidthTx = rand.Float64() * 5000
		d.HBMBandwidthUtil = d.Utilization * 0.8

		// 6. 计数器模拟 (单调递增)
		d.LinkUpNum += float64(rand.Intn(2))
		d.RoCERxAllPkt += float64(rand.Intn(1000))
		d.RoCETxAllPkt += float64(rand.Intn(1000))
		
		// 7. PCIe 带宽 (MB/ms)
		d.PCIeRxPBW = rand.Float64() * 10
		d.PCIeTxPBW = rand.Float64() * 10

		// 8. HCCS 单链路
		for i := 1; i <= 7; i++ {
			d.HCCSLinkTx[i] = rand.Float64() * 20
			d.HCCSLinkRx[i] = rand.Float64() * 20
		}
		
		// 9. 光模块功率
		for i := 0; i < 4; i++ {
			d.OpticalTxPower[i] = 1.5 + rand.Float64()*0.5
			d.OpticalRxPower[i] = 1.2 + rand.Float64()*0.4
		}
		d.OpticalTemp = d.Temperature - 10
		d.OpticalVcc = 3300 + rand.Float64()*50
	}
}

func clamp(v, min, max float64) float64 {
	if v < min { return min }
	if v > max { return max }
	return v
}
