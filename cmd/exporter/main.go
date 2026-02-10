package main

import (
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"

	"huawei_ascend_mock_data/internal/collector"
	"huawei_ascend_mock_data/internal/config"
	"huawei_ascend_mock_data/internal/simulator"

	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	configPath := flag.String("config", "configs/config.yaml", "Path to config file")
	flag.Parse()

	// 1. 加载配置
	cfg, err := config.LoadConfig(*configPath)
	if err != nil {
		log.Printf("Warning: failed to load config from %s: %v. Using default values.", *configPath, err)
		cfg = &config.Config{}
		cfg.Server.Port = 9401
		cfg.Server.MetricsPath = "/metrics"
		cfg.Simulator.NPUCount = 8
		cfg.Simulator.ModelName = "Atlas 910"
		cfg.Simulator.UpdateInterval = "5s"
		cfg.Simulator.ContainerNames = []string{"train-0", "train-1"}
		cfg.Simulator.Namespace = "default"
	}

	// 2. 初始化数据模拟器
	sim := simulator.NewSimulator(&cfg.Simulator)
	sim.Start()

	// 3. 注册 Prometheus 收集器
	npuCollector := collector.NewNPUCollector(sim)
	prometheus.MustRegister(npuCollector)

	// 4. 启动 HTTP 服务
	http.Handle(cfg.Server.MetricsPath, promhttp.Handler())
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Write([]byte(fmt.Sprintf(`<html>
			<head><title>Huawei Ascend NPU Exporter Mock</title></head>
			<body>
			<h1>Huawei Ascend NPU Exporter Mock</h1>
			<p><a href="%s">Metrics</a></p>
			</body>
			</html>`, cfg.Server.MetricsPath)))
	})

	addr := fmt.Sprintf(":%d", cfg.Server.Port)
	log.Printf("Starting Huawei Ascend NPU Exporter Mock on %s%s", addr, cfg.Server.MetricsPath)
	if err := http.ListenAndServe(addr, nil); err != nil {
		log.Fatalf("Error starting server: %v", err)
		os.Exit(1)
	}
}
