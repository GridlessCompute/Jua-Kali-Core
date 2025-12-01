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
	MINER_IP string = "192.168.10.101"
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

	file, err := os.Open(filepath.Join(confDir, "juakali", "coreConfig.json"))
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
			ClockJump:       20,
			MinClock:        300,
			MaxClock:        700,
			MinMinerVoltage: 11.5,
			MaxMinerVoltage: 13.5,
		},
	}

	conf, err := json.MarshalIndent(basicConfig, "", "  ")
	if err != nil {
		return fmt.Errorf("error processing basic config: %w", err)
	}

	confDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("error fetching config dir: %w", err)

	}

	folderpath := filepath.Join(confDir, "juakali")
	confPath := filepath.Join(folderpath, "coreConfig.json")

	_, err = os.Stat(folderpath)
	if os.IsNotExist(err) {
		if err := os.Mkdir(folderpath, 0755); err != nil {
			return fmt.Errorf("error creating new config folder: %w", err)
		}

		fmt.Println("Created New Conf Dir...")
	}

	_, err = os.Stat(confPath)
	if os.IsNotExist(err) {
		if err := os.WriteFile(confPath, conf, 0644); err != nil {
			return fmt.Errorf("error creating new config folder: %w", err)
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

	// Get Config
	if err := makeConfigIfNeeded(); err != nil {
		fmt.Printf("Error while checking if need make new config: %v\n", err)
		fmt.Println("EXITING...")
		os.Exit(1)
	}

	conf, err := readConfig()
	if err != nil {
		fmt.Printf("Error while reading config: %v\n", err)
		fmt.Println("EXITING...")
		os.Exit(1)
	}

	// Populate Prom Metrics
	gauges.CreateGauges(registry)

	// Create Miner
	miner = epicapi.New(conf.MinerIP, "4028", "letmein")

	// Get Saved Batter Config
	pulledbattinfo, err := socket.ReadBattInfo()
	if err != nil {
		fmt.Printf("Error trying to read battinfo: %v\nUsing fallback values", err)
		conf.Control.BattInfo.MaximumVoltage = 12.75
		conf.Control.BattInfo.MinimumVoltage = 11.75
	} else {
		battInfo = pulledbattinfo
		conf.Control.BattInfo = battInfo
	}

	// Main Control Loop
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

	// Metrics Loop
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
