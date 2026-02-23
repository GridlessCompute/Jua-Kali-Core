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

const (
	MINER_IP string = "192.168.10.101"
)

func main() {
	var (
		poolInfo  = &socket.PoolInfo{}
		powerInfo = &socket.PowerInfo{}
		status    = &socket.Status{}
		minerInfo = &socket.MinerInfo{}
		miner     = &epicapi.EpicApi{}
		gauges    = &data.Gauges{}
		battInfo  = &socket.BatteryInfo{}
		registry  = prometheus.NewRegistry()
	)

	// Get Config
	if err := config.MakeConfigIfNeeded(); err != nil {
		fmt.Printf("Error while checking if need make new config: %v\n", err)
		fmt.Println("EXITING...")
		os.Exit(1)
	}

	conf, err := config.ReadConfig()
	if err != nil {
		fmt.Printf("Error while reading config: %v\n", err)
		fmt.Println("EXITING...")
		os.Exit(1)
	}

	// Get Saved Battery Config
	pulledbattinfo, err := socket.ReadBattInfo()
	if err != nil {
		fmt.Printf("Error trying to read battinfo, Using fallback values: %v\n", err)
		conf.Control.BattInfo.MaximumVoltage = 12.75
		conf.Control.BattInfo.MinimumVoltage = 11.75
	} else {
		battInfo = pulledbattinfo
		conf.Control.BattInfo = battInfo
	}

	// Populate Prom Metrics
	// TODO: 5: Modify to work with TODO-4
	gauges.CreateGauges(registry)

	// TODO: 2: Dynamically create miners
	var Miners []*epicapi.EpicApi
	for _, ip := range conf.MinerIP {
		Miners = append(Miners, epicapi.New(ip, "4028", "letmein"))
	}

	// Main Control Loop
	// TODO: 3: Dynamically control miners
	for _, miner := range Miners {
		go func() {
			var (
				dataTick  = time.NewTicker(5 * time.Second)
				minerTick = time.NewTicker(10 * time.Second)
				cont      = control.NewControl(conf.Control, miner)
			)

			for {
				select {
				case <-dataTick.C:
					go func() {
						gauges.SetPowerMetrics(powerInfo)

						sum, err := data.GetMinerSummary(miner)
						if err != nil {
							fmt.Printf("Error while getting miner info: %v", err)
							return
						}

						gauges.SetMinerMetrics(sum)
					}()
				case <-minerTick.C:
					go func() {
						pulledbattinfo, err := socket.ReadBattInfo()
						if err != nil {
							fmt.Printf("Error trying to read battinfo: %v\nUsing fallback values", err)
							conf.Control.BattInfo.MaximumVoltage = 12.75
							conf.Control.BattInfo.MinimumVoltage = 11.75
						} else {
							battInfo = pulledbattinfo
							conf.Control.BattInfo = battInfo
						}

						if err := cont.VoltageControlSimple(powerInfo.Voltage); err != nil {
							fmt.Printf("Error While trying to control machine: %v", err)
						}
					}()
				}
			}
		}()
	}

	// Metrics Loop
	// TODO: 4: Reconfigure Prom server to capture and tag miner data by MACID
	go func() {
		fmt.Println("Starting Prometheus Data Server...")
		http.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
		if err := http.ListenAndServe(":2112", nil); err != nil {
			fmt.Printf("Error While running Prometheus data server: %v\n", err)
			fmt.Println("EXITING...")
			os.Exit(1)
		}
	}()

	// Socket Server
	if err := socket.SocketServer(
		poolInfo,
		powerInfo,
		status,
		minerInfo,
		miner,
		battInfo,
		conf.Socket,
		MINER_IP,
	); err != nil {
		fmt.Printf("Error while running Linux socket API: %v\n", err)
		fmt.Println("EXITING...")
		os.Exit(1)
	}
}
