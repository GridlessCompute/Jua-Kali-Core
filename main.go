package main

import (
	"bluecollarCore/src/control"
	"bluecollarCore/src/data"
	"bluecollarCore/src/socket"
	"fmt"
	"time"

	"github.com/GridlessCompute/epicapi"
	"github.com/prometheus/client_golang/prometheus"
)

const (
	SOC_LOWER_BOUND float64 = 75.0
	MINER_IP        string  = "192.168.10.101"
)

func main() {
	var (
		poolInfo  = socket.PoolInfo{}
		powerInfo = socket.PowerInfo{}
		status    = socket.Status{}
		minerInfo = socket.MinerInfo{}
		miner     = epicapi.EpicApi{}
		gauges    = data.Gauges{}
		registry  = prometheus.NewRegistry()
	)

	gauges.CreateGauges(registry)

	miner = *epicapi.New(MINER_IP, "4028", "letmein")

	go func() {
		var voltageTick = time.NewTicker(30 * time.Second)
		var dataTick = time.NewTicker(5 * time.Second)

		for {
			select {
			case <-voltageTick.C:
				if powerInfo.Soc > SOC_LOWER_BOUND {
					fmt.Println("Battery SOC is Above 75%, Setting miner voltage...")
					if err := control.VoltageControlBMS(float64(powerInfo.Voltage), &miner); err != nil {
						fmt.Printf("Error whlie trying to set miner voltage: %v", err)
					}
					if err := miner.Post.Miner(true); err != nil {
						fmt.Printf("Error whlie trying to set miner on: %v", err)
					}
				} else {
					fmt.Println("Battey SOC is below 75%, Stopping all mining...")
					if err := miner.Post.Miner(false); err != nil {
						fmt.Printf("error while trying to stop mining: %v", err)
					}
				}
			case <-dataTick.C:
				sum, err := data.GetMinerSummary(&miner)
				if err != nil {
					fmt.Printf("Error shile getting miner info: %v", err)
				} else {
					data.SetMinerMetrics(&gauges, sum)
					data.SetBmsMetrics(&gauges, &powerInfo)
				}
			}
		}
	}()

	// I believe this is a blocking FN
	if err := socket.SocketServer(&poolInfo, &powerInfo, &status, &minerInfo, &miner, MINER_IP); err != nil {
		fmt.Println(err)
	}
}
