package config

import (
	"bluecollarCore/src/control"
	"bluecollarCore/src/socket"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

// TODO: 1: Allow configuration of multiple miners
type Config struct {
	MinerIP []string            `json:"minerip"`
	Socket  socket.Config       `json:"socket"`
	Control control.ControlConf `json:"control"`
}

func ReadConfig() (*Config, error) {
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

func MakeConfigIfNeeded() error {
	basicConfig := Config{
		MinerIP: []string{"192.168.10.101"},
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
