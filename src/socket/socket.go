package socket

import (
	"encoding/json"
	"fmt"
	"io"
	"net"
	"os"

	"github.com/GridlessCompute/epicapi"
	"github.com/gin-gonic/gin"
)

const SOCKET_PATH = "/tmp/bluecollar.sock"

var CURRENT_IDS = []int{0, 1, 2}
var VOLTAGE_IDS = []int{3}

type (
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
		Message float64 `json:"message"`
		ID      float64 `json:"id"`
	}

	PowerInfo struct {
		Amps    float64
		Soc     float64
		Voltage float64
		Current float64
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
		Type     string `json:"type"`
		Capacity int    `json:"capacity"`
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

func NewRouter(
	poolInfo *PoolInfo,
	powerInfo *PowerInfo,
	statusInfo *Status,
	minerInfo *MinerInfo,
	miner *Miner,
) (*gin.Engine, error) {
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

func NewListener() (net.Listener, error) {
	listener, err := net.Listen("unix", SOCKET_PATH)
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
	minerIP string,
) error {
	if err := os.RemoveAll(SOCKET_PATH); err != nil {
		return err
	}

	miner := Miner{Miner: incomingMiner, IP: minerIP}

	// TODO: NEED TO PASS IN
	r, err := NewRouter(
		poolInfo,
		powerInfo,
		status,
		minerInfo,
		&miner,
	)
	if err != nil {
		return err
	}

	l, err := NewListener()
	if err != nil {
		return err
	}
	defer l.Close()

	if err := r.RunListener(l); err != nil {
		return err
	}

	return nil
}

func GetBattery(ctx *gin.Context) {
	var battInfo BatteryInfo

	file, err := os.Open("battInfo.json")
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}
	defer file.Close()

	byteVal, err := io.ReadAll(file)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if err := json.Unmarshal(byteVal, &battInfo); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, battInfo)
}

func ReadPoolJSON() (*PoolsJSON, error) {
	var poolinfo PoolsJSON

	file, err := os.Open("poolinfo.json")
	if err != nil {
		return nil, fmt.Errorf("failed to open poolinfo json file: %W", err)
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
	updatedJSON, err := json.MarshalIndent(data, "", "	")
	if err != nil {
		return fmt.Errorf("failed to update poolinfo JSON: %W", err)
	}

	if err := os.WriteFile("poolinfo.json", updatedJSON, 0644); err != nil {
		return fmt.Errorf("failed to write to poolinfo json file: %w", err)
	}

	return nil
}

func (s *Status) GetStatus(ctx *gin.Context) {
	// Need to break this out into a FN that can pull the actual states or those states get pushed here
	ctx.JSON(200, gin.H{
		"network":  s.Network,
		"internal": s.Internal,
		"hardware": s.Hardware,
	})
}

func (p *PoolInfo) GetMetricsPool(ctx *gin.Context) {
	ctx.JSON(200, gin.H{
		"uptime":           p.Uptime,
		"lastworktime":     p.LastWorkTime,
		"workreceived":     p.WorkReceived,
		"acceptedshare":    p.AcceptedShares,
		"rejectedshares":   p.RejectedShares,
		"submittedshares":  p.SubmittedShares,
		"lastacceptedtime": p.LastAcceptedTime,
	})
}

// func GetMetricsPowerDay(ctx *gin.Context) {
// 	ctx.JSON(200, gin.H{
// 		"PLACEHOLDER": "NEED TO PULL FROM PROM",
// 	})
// }
//
// func GetMetricsPowerMonth(ctx *gin.Context) {
// 	ctx.JSON(200, gin.H{
// 		"PLACEHOLDER": "NEED TO PULL FROM PROM",
// 	})
// }

func (mi *MinerInfo) GetMinerPool(ctx *gin.Context) {
	pools, err := ReadPoolJSON()
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{
		"passwd": pools.Passwd,
		"url":    pools.URL,
		"wallet": pools.Wallet,
		"worker": pools.Worker,
	})
}

func (p *PowerInfo) PostSerial(ctx *gin.Context) {
	var msg Message
	if err := ctx.BindJSON(&msg); err != nil {
		fmt.Println(err)
		ctx.JSON(500, gin.H{"message": err.Error()})
		return
	}

	fmt.Printf("SERIAL IN: ID: %f VALUE: %.02f\n", msg.ID, msg.Message)
	ctx.IndentedJSON(200, gin.H{"message": "success"})
}

func (p *PowerInfo) PostBMSCurrent(ctx *gin.Context) {
	if err := ctx.BindJSON(&p.Current); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("SOC: %.02f\n", p.Current)
	ctx.IndentedJSON(200, p.Current)
}

func (p *PowerInfo) PostBmsSoc(ctx *gin.Context) {
	if err := ctx.BindJSON(&p.Soc); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("SOC: %.02f\n", p.Soc)
	ctx.IndentedJSON(200, p.Soc)
}

func (p *PowerInfo) PostBmsVoltage(ctx *gin.Context) {
	if err := ctx.BindJSON(&p.Voltage); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("SOC: %.02f\n", p.Voltage)
	ctx.IndentedJSON(200, p.Voltage)
}

func (m *Miner) PostMinerPool(ctx *gin.Context) {
	var poolInfo PoolsJSON

	if err := ctx.BindJSON(&poolInfo); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if err := WritePoolJSON(&poolInfo); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	conf := epicapi.StratumConfig{
		Login:    poolInfo.Wallet,
		Password: poolInfo.Passwd,
		Pool:     poolInfo.URL,
	}

	if err := m.Miner.Post.Coin([]epicapi.StratumConfig{conf}, "BTC", true); err != nil {
		fmt.Println(err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.IndentedJSON(200, gin.H{"message": "success"})
}

func postBattery(ctx *gin.Context) {
	var value BatteryInfo

	if err := ctx.BindJSON(&value); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	updatedJSON, err := json.MarshalIndent(value, "", "	")
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if err := os.WriteFile("battinfo.json", updatedJSON, 0644); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{"message": "success"})
}
