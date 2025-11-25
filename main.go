package main

import (
	"bluecollarCore/src/control"
	"bluecollarCore/src/data"
	"bluecollarCore/src/socket"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/GridlessCompute/epicapi"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

const (
	SOC_LOWER_BOUND float64 = 75.0
	MINER_IP        string  = "192.168.10.101"
)

type Config struct {
	MinerIP string              `json:"minerip"`
	Socket  socket.Config       `json:"socket"`
	Control control.ControlConf `json:"control"`
}

func readConfig() (*Config, error) {
	confDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("error fetching config dir: %w", err)
	}

	file, err := os.Open(filepath.Join(confDir, "juakaliCore", "config.json"))
	if err != nil {
		return nil, fmt.Errorf("error opening config file: %w", err)
	}
	defer file.Close()

	var conf Config
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&conf); err != nil {
		return nil, fmt.Errorf("error decoding config: %w", err)
	}

	return &conf, nil
}

func makeConfigIfNeeded() error {
	basicConfig := Config{
		MinerIP: "192.168.10.101",
		Socket: socket.Config{
			SocketFile: "/tmp/bluecollar.sock",
		},
		Control: control.ControlConf{
			ClockJump:  40,
			MinClock:   275,
			MaxClock:   700,
			MinVoltage: 11.5,
			MaxVoltage: 15,
		},
	}

	conf, err := json.Marshal(basicConfig)
	if err != nil {
		return fmt.Errorf("error processing basic config: %w", err)
	}

	confDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("error fetching config dir: %w", err)
	}

	_, err = os.Stat(filepath.Join(confDir, "juakaliCore", "config.json"))
	if os.IsNotExist(err) {
		if err := os.WriteFile("config.json", conf, 0644); err != nil {
			return fmt.Errorf("error creating new basic config: %w", err)
		}
		fmt.Println("Created new basic config...")
	} else if err != nil {
		return fmt.Errorf("error while checking for file: %w", err)
	} else {
		fmt.Println("Found Config File...")
	}

	return nil
}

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

	if err := makeConfigIfNeeded(); err != nil {
		fmt.Printf("Error while checking if need make new config: %v\n", err)
	}

	conf, err := readConfig()
	if err != nil {
		fmt.Printf("Error while reading config: %v\n", err)
		os.Exit(1)
	}

	gauges.CreateGauges(registry)

	miner = epicapi.New(conf.MinerIP, "4028", "letmein")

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
		fmt.Println(err)
	}
}
