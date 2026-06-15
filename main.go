package main

import (
	"bluecollarCore/src/config"
	"bluecollarCore/src/control"
	"bluecollarCore/src/data"
	"bluecollarCore/src/socket"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/GridlessCompute/epicapi"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

func main() {
	if err := config.MakeConfigIfNeeded(); err != nil {
		fmt.Printf("Error during config initialization: %v\n", err)
		os.Exit(1)
	}

	conf, err := config.ReadConfig()
	if err != nil {
		fmt.Printf("Error reading config: %v\n", err)
		os.Exit(1)
	}

	var (
		poolInfo  = &socket.PoolInfo{}
		powerInfo = &socket.PowerInfo{}
		status    = &socket.Status{}
		minerInfo = &socket.MinerInfo{}
		gauges    = &data.Gauges{}
		battInfo  = &config.BatteryInfo{}
		registry  = prometheus.NewRegistry()
	)

	gauges.CreateGauges(registry)

	miner := epicapi.New(conf.MinerIP, "4028", "letmein")

	// Load initial battery info
	if pulled, err := config.ReadBattInfo(); err != nil {
		fmt.Printf("Warning: error reading battinfo, using defaults: %v\n", err)
		battInfo.MaximumVoltage = 12.75
		battInfo.MinimumVoltage = 11.75
	} else {
		battInfo = pulled
	}
	conf.Control.BattInfo = battInfo

	// Start services
	go runControlLoop(conf, miner, powerInfo, gauges)
	go runMetricsServer(registry)

	// Main service is the Socket API (blocks)
	fmt.Println("Starting Socket Server...")
	if err := socket.SocketServer(
		poolInfo,
		powerInfo,
		status,
		minerInfo,
		miner,
		battInfo,
		conf.Socket,
		conf.MinerIP,
	); err != nil {
		fmt.Printf("Fatal: error running socket server: %v\n", err)
		os.Exit(1)
	}
}

func runControlLoop(conf *config.Config, miner *epicapi.EpicApi, powerInfo *socket.PowerInfo, gauges *data.Gauges) {
	var (
		dataTick  = time.NewTicker(5 * time.Second)
		minerTick = time.NewTicker(10 * time.Second)
		cont      = control.NewControl(conf.Control, miner)
	)
	defer dataTick.Stop()
	defer minerTick.Stop()

	for {
		select {
		case <-dataTick.C:
			updateMetrics(miner, powerInfo, gauges)
		case <-minerTick.C:
			updateControl(conf, powerInfo, cont)
		}
	}
}

func updateMetrics(miner *epicapi.EpicApi, powerInfo *socket.PowerInfo, gauges *data.Gauges) {
	gauges.SetPowerMetrics(powerInfo)

	sum, err := data.GetMinerSummary(miner)
	if err != nil {
		fmt.Printf("Error getting miner summary: %v\n", err)
		return
	}

	gauges.SetMinerMetrics(sum)
}

func updateControl(conf *config.Config, powerInfo *socket.PowerInfo, cont *control.Control) {
	// Refresh battery info periodically
	if pulled, err := config.ReadBattInfo(); err == nil {
		conf.Control.BattInfo = pulled
		cont.Conf.BattInfo = pulled
	}

	powerInfo.Lock()
	voltage := powerInfo.Voltage
	powerInfo.Unlock()

	if err := cont.VoltageControlSimple(voltage); err != nil {
		fmt.Printf("Error during voltage control: %v\n", err)
	}
}

func runMetricsServer(registry *prometheus.Registry) {
	fmt.Println("Starting Prometheus Metrics Server on :2112...")
	http.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
	if err := http.ListenAndServe(":2112", nil); err != nil {
		fmt.Printf("Fatal: error running prometheus server: %v\n", err)
		os.Exit(1)
	}
}
