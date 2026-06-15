package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
)

type Config struct {
	MinerIP string      `json:"minerip"`
	Socket  SocketConf  `json:"socket"`
	Control ControlConf `json:"control"`
}

type SocketConf struct {
	SocketFile string `json:"socketfile"`
}

type ControlConf struct {
	ClockJump       float64      `json:"clockjump"`
	MinClock        float64      `json:"minclock"`
	MaxClock        float64      `json:"maxclock"`
	MinMinerVoltage float64      `json:"minminervoltage"`
	MaxMinerVoltage float64      `json:"maxminervoltage"`
	BattInfo        *BatteryInfo `json:"-"` // Not usually in coreConfig.json but attached at runtime
}

type BatteryInfo struct {
	Type           string  `json:"type"`
	MinimumVoltage float64 `json:"minimum_voltage"`
	MaximumVoltage float64 `json:"maximum_voltage"`
}

type PoolsJSON struct {
	Passwd string `json:"passwd"`
	URL    string `json:"url"`
	Wallet string `json:"wallet"`
	Worker string `json:"worker"`
}

type MinerPoolConfig struct {
	Param struct {
		Coin           string               `json:"coin"`
		StratumConfigs []MinerStratumConfig `json:"stratum_configs"`
		UniqueID       bool                 `json:"unique_id"`
	} `json:"param"`
	Password string `json:"password"`
}

type MinerStratumConfig struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	Pool     string `json:"pool"`
}

func GetConfigDir() (string, error) {
	confDir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("error fetching config dir: %w", err)
	}
	return filepath.Join(confDir, "juakali"), nil
}

func ReadConfig() (*Config, error) {
	folderpath, err := GetConfigDir()
	if err != nil {
		return nil, err
	}

	file, err := os.Open(filepath.Join(folderpath, "coreConfig.json"))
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
		MinerIP: "192.168.10.101",
		Socket: SocketConf{
			SocketFile: "/tmp/bluecollar.sock",
		},
		Control: ControlConf{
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

	folderpath, err := GetConfigDir()
	if err != nil {
		return err
	}

	confPath := filepath.Join(folderpath, "coreConfig.json")

	if _, err := os.Stat(folderpath); os.IsNotExist(err) {
		if err := os.Mkdir(folderpath, 0755); err != nil {
			return fmt.Errorf("error creating new config folder: %w", err)
		}
		fmt.Println("Created New Conf Dir...")
	}

	if _, err := os.Stat(confPath); os.IsNotExist(err) {
		if err := os.WriteFile(confPath, conf, 0644); err != nil {
			return fmt.Errorf("error creating new config file: %w", err)
		}
		fmt.Println("Created new basic config...")
	} else if err != nil {
		return fmt.Errorf("error while checking for config file: %w", err)
	} else {
		fmt.Println("Found Config File...")
	}

	return nil
}

func ReadPoolJSON() (*PoolsJSON, error) {
	folderPath, err := GetConfigDir()
	if err != nil {
		return nil, err
	}

	infoPath := filepath.Join(folderPath, "poolinfo.json")
	file, err := os.Open(infoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open poolinfo.json: %w", err)
	}
	defer file.Close()

	byteVal, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read poolinfo json file: %w", err)
	}

	var poolinfo PoolsJSON
	if err := json.Unmarshal(byteVal, &poolinfo); err != nil {
		return nil, fmt.Errorf("failed to parse poolinfo json file: %w", err)
	}

	return &poolinfo, nil
}

func WritePoolJSON(data *PoolsJSON) error {
	folderPath, err := GetConfigDir()
	if err != nil {
		return err
	}

	infoPath := filepath.Join(folderPath, "poolinfo.json")
	updatedJSON, err := json.MarshalIndent(data, "", "\t")
	if err != nil {
		return fmt.Errorf("failed to update poolinfo JSON: %w", err)
	}

	if err := os.WriteFile(infoPath, updatedJSON, 0644); err != nil {
		return fmt.Errorf("failed to write to poolinfo json file: %w", err)
	}

	return nil
}

func ReadBattInfo() (*BatteryInfo, error) {
	folderPath, err := GetConfigDir()
	if err != nil {
		return nil, err
	}

	infoPath := filepath.Join(folderPath, "battinfo.json")
	file, err := os.Open(infoPath)
	if err != nil {
		return nil, fmt.Errorf("failed to open battinfo.json: %w", err)
	}
	defer file.Close()

	byteVal, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read battinfo.json: %w", err)
	}

	var battInfo BatteryInfo
	if err := json.Unmarshal(byteVal, &battInfo); err != nil {
		return nil, fmt.Errorf("failed to parse battinfo.json: %w", err)
	}

	return &battInfo, nil
}

func WriteBattInfo(data *BatteryInfo) error {
	folderPath, err := GetConfigDir()
	if err != nil {
		return err
	}

	infoPath := filepath.Join(folderPath, "battinfo.json")
	updatedJSON, err := json.MarshalIndent(data, "", "\t")
	if err != nil {
		return fmt.Errorf("failed to update battinfo JSON: %w", err)
	}

	if err := os.WriteFile(infoPath, updatedJSON, 0644); err != nil {
		return fmt.Errorf("failed to write to battinfo json file: %w", err)
	}

	return nil
}
