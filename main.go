package main

import (
	"bluecollarCore/src/control"
	"bluecollarCore/src/data"
	"bluecollarCore/src/socket"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/GridlessCompute/epicapi"
	"github.com/prometheus/client_golang/prometheus"
)

const (
	SOC_LOWER_BOUND float64 = 75.0
	MINER_IP        string  = "192.168.100.101"
)

type PoolsJSON struct {
	Passwd string `json:"passwd"`
	URL    string `json:"url"`
	Wallet string `json:"wallet"`
	Worker string `json:"worker"`
}

func TouchPoolsJSON() error {
	_, err := os.Create("poolinfo.json")
	if err != nil {
		return err
	}
	return nil
}

func IsPoolsJSON() error {
	dir, err := os.UserHomeDir()
	file := filepath.Join(dir, "poolinfo.json")
	_, err = os.Open(file)

	if os.IsNotExist(err) {
		return err
	}

	return nil
}

func ReadPoolJSON() error {
	// TODO:
	return nil
}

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

	go func() {
		var voltageTick = time.NewTicker(30 * time.Second)
		var dataTick = time.NewTicker(5 * time.Second)

		for {
			select {
			case <-voltageTick.C:
				if powerInfo.Soc > SOC_LOWER_BOUND {
					fmt.Println("Battery SOC is Above 75%, Setting miner voltage...")
					if err := control.VoltageControl(float64(powerInfo.Voltage), &miner); err != nil {
						fmt.Printf("Error shlie trying to set miner voltage: %v", err)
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
				}
				data.SetMinerMetrics(&gauges, sum)
				data.SetBmsMetrics(&gauges, &powerInfo)
			}
		}
	}()

	// I believe this is a blocking FN
	if err := socket.SocketServer(&poolInfo, &powerInfo, &status, &minerInfo, &miner, MINER_IP); err != nil {
		fmt.Println(err)
	}
}
