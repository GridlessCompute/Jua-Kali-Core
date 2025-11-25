package main

import (
	"bluecollarCore/src/control"
	"bluecollarCore/src/data"
	"bluecollarCore/src/socket"
	"fmt"
	"net/http"
	"time"

	"github.com/GridlessCompute/epicapi"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	SOC_LOWER_BOUND float64 = 75.0
	MINER_IP        string  = "192.168.10.101"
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

	gauges.CreateGauges(registry)

	miner = epicapi.New(MINER_IP, "4028", "letmein")

	go func() {
		var (
			dataTick  = time.NewTicker(5 * time.Second)
			minerTick = time.NewTicker(10 * time.Second)
			cont      = control.NewControl(battInfo.MinimumVoltage, miner)
		)

		for {
			select {
			case <-dataTick.C:
				go func() {
					gauges.SetBmsMetrics(powerInfo)
					fmt.Printf("AUX_ONE: %f\n", powerInfo.CurrentOne)
				}()
			case <-minerTick.C:
				go func() {
					if err := cont.VoltageControlLeadAcidSimple(powerInfo.Voltage); err != nil {
						fmt.Printf("Error While trying to control machine: %v", err)
					}

					sum, err := data.GetMinerSummary(miner)
					if err != nil {
						fmt.Printf("Error while getting miner info: %v", err)
					} else {
						gauges.SetMinerMetrics(sum)
					}
				}()
			}
		}
	}()

	go func() {
		fmt.Println("Starting Prom")
		http.Handle("/metrics", promhttp.HandlerFor(registry, promhttp.HandlerOpts{}))
		fmt.Println(http.ListenAndServe(":2112", nil))
	}()

	if err := socket.SocketServer(poolInfo, powerInfo, status, minerInfo, miner, battInfo, MINER_IP); err != nil {
		fmt.Println(err)
	}
}
