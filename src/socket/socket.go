package socket

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"sync"

	"github.com/GridlessCompute/epicapi"
	"github.com/gin-gonic/gin"
)

const SOCKET_PATH = "/tmp/bluecollar.sock"

type (
	Config struct {
		SocketFile string `json:"socketfile"`
	}

	Status struct {
		Network  bool
		Internal bool
		Hardware bool
	}

	PoolInfo struct {
		Uptime           float64
		LastWorkTime     float64
		WorkReceived     float64
		AcceptedShares   float64
		RejectedShares   float64
		SubmittedShares  float64
		LastAcceptedTime float64
	}

	Message struct {
		Message []Data `json:"msg"`
	}

	Data struct {
		Channel int     `json:"channel"`
		Name    string  `json:"name"`
		Value   float64 `json:"value"`
	}

	PowerInfo struct {
		Mu           sync.Mutex
		BMSAmps      float64
		BMSSoc       float64
		BMSVoltage   float64
		Voltage      float64
		CurrentOne   float64
		CurrentTwo   float64
		CurrentThree float64
	}

	MinerInfo struct {
		Passwd string
		Pool   string
		Worker string
	}

	Miner struct {
		IP    string
		Miner *epicapi.EpicApi
	}

	BatteryInfo struct {
		Type           string  `json:"type"`
		MinimumVoltage float64 `json:"minimum_voltage"`
		MaximumVoltage float64 `json:"maximum_voltage"`
	}

	PoolsJSON struct {
		Passwd string `json:"passwd"`
		URL    string `json:"url"`
		Wallet string `json:"wallet"`
		Worker string `json:"worker"`
	}

	PoolConfig struct {
		Param struct {
			Coin           string      `json:"coin"`
			StratumConfigs []StratConf `json:"stratum_configs"`
			UniqueID       bool        `json:"unique_id"`
		} `json:"param"`
		Password string `json:"password"`
	}

	StratConf struct {
		Login    string `json:"login"`
		Password string `json:"password"`
		Pool     string `json:"pool"`
	}
)

func (p *PowerInfo) Lock() {
	p.Mu.Lock()
}

func (p *PowerInfo) Unlock() {
	p.Mu.Unlock()
}

func NewRouter(
	poolInfo *PoolInfo,
	powerInfo *PowerInfo,
	statusInfo *Status,
	minerInfo *MinerInfo,
	miner *Miner,
	battInfo *BatteryInfo,
) (*gin.Engine, error) {
	gin.DefaultWriter = io.Discard
	router := gin.Default()

	router.GET("/battery", GetBattery)
	router.GET("/metrics/pool", poolInfo.GetMetricsPool) // To WebGUI
	router.GET("/miner/pool", minerInfo.GetMinerPool)    // To WebGUI // Info pulled from poolinfo.json

	router.POST("/battery", postBattery)                  // From WebGUI
	router.POST("/bms/current", powerInfo.PostBMSCurrent) // From serial converter
	router.POST("/bms/soc", powerInfo.PostBmsSoc)         // From serial converter
	router.POST("/bms/voltage", powerInfo.PostBmsVoltage) // From serial converter
	router.POST("/miner/pool", miner.PostMinerPool)       // From WebGUI
	router.POST("/serial", powerInfo.PostSerial)          // From serial converter

	return router, nil
}

func NewListener(config Config) (net.Listener, error) {
	listener, err := net.Listen("unix", config.SocketFile)
	if err != nil {
		return nil, err
	}

	return listener, nil
}

func SocketServer(
	poolInfo *PoolInfo,
	powerInfo *PowerInfo,
	status *Status,
	minerInfo *MinerInfo,
	incomingMiner *epicapi.EpicApi,
	battInfo *BatteryInfo,
	conf Config,
	minerIP string,
) error {
	if err := os.RemoveAll(SOCKET_PATH); err != nil {
		return err
	}

	miner := Miner{Miner: incomingMiner, IP: minerIP}

	r, err := NewRouter(
		poolInfo,
		powerInfo,
		status,
		minerInfo,
		&miner,
		battInfo,
	)
	if err != nil {
		return err
	}

	l, err := NewListener(conf)
	if err != nil {
		return err
	}
	defer l.Close()

	if err := r.RunListener(l); err != nil {
		return err
	}

	return nil
}

func ReadPoolJSON() (*PoolsJSON, error) {
	var poolinfo PoolsJSON

	confDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("Failed to get user config dir: %w\n", err)
	}

	folderPath := filepath.Join(confDir, "juakali")
	infoPath := filepath.Join(folderPath, "poolinfo.json")

	file, err := os.Open(infoPath)
	if err != nil {
		return nil, fmt.Errorf("Failed to open poolinfo.json: %w\n", err)
	}
	defer file.Close()

	byteVal, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read poolinfo json file: %w", err)
	}

	if err := json.Unmarshal(byteVal, &poolinfo); err != nil {
		return nil, fmt.Errorf("failed to parse poolinfo json file: %w", err)
	}

	return &poolinfo, nil
}

func WritePoolJSON(data *PoolsJSON) error {
	confDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("Failed to get user config dir: %w\n", err)
	}

	folderPath := filepath.Join(confDir, "juakali")
	infoPath := filepath.Join(folderPath, "poolinfo.json")

	updatedJSON, err := json.MarshalIndent(data, "", "\t")
	if err != nil {
		return fmt.Errorf("failed to update poolinfo JSON: %W", err)
	}

	if err := os.WriteFile(infoPath, updatedJSON, 0644); err != nil {
		return fmt.Errorf("failed to write to poolinfo json file: %w", err)
	}

	return nil
}

func ReadBattInfo() (*BatteryInfo, error) {
	var battInfo BatteryInfo

	confDir, err := os.UserConfigDir()
	if err != nil {
		return nil, fmt.Errorf("Failed to get user config dir: %w\n", err)
	}

	folderPath := filepath.Join(confDir, "juakali")
	infoPath := filepath.Join(folderPath, "battinfo.json")

	file, err := os.Open(infoPath)
	if err != nil {
		return nil, fmt.Errorf("Failed to open battinfo.json: %w\n", err)
	}
	defer file.Close()

	byteVal, err := io.ReadAll(file)
	if err != nil {
		return nil, fmt.Errorf("failed to read battinfo.json: %w\n", err)
	}

	if err := json.Unmarshal(byteVal, &battInfo); err != nil {
		return nil, fmt.Errorf("failed to parse battinfo.json: %w\n", err)
	}

	return &battInfo, nil
}

func WriteBattInfo(data *BatteryInfo) error {
	confDir, err := os.UserConfigDir()
	if err != nil {
		return fmt.Errorf("Failed to get user config dir: %w\n", err)
	}

	folderPath := filepath.Join(confDir, "juakali")
	infoPath := filepath.Join(folderPath, "battinfo.json")

	updatedJSON, err := json.MarshalIndent(data, "", "\t")
	if err != nil {
		return fmt.Errorf("failed to update battinfo JSON: %W", err)
	}

	if err := os.WriteFile(infoPath, updatedJSON, 0644); err != nil {
		return fmt.Errorf("failed to write to battinfo json file: %w", err)
	}

	return nil
}
