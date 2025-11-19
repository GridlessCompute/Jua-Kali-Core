package socket

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"

	"github.com/GridlessCompute/epicapi"
	"github.com/gin-gonic/gin"
)

const SOCKET_PATH = "/tmp/bluecollar.sock"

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
)

func NewRouter(
	poolInfo *PoolInfo,
	powerInfo *PowerInfo,
	statusInfo *Status,
	minerInfo *MinerInfo,
	miner *Miner,
) (*gin.Engine, error) {
	router := gin.Default()

	// BELOW ONLY FOR TESTING
	statusInfo.Network = true
	statusInfo.Internal = true
	statusInfo.Hardware = true

	/* ----- DONE ----- */
	router.GET("/battery", getBattery)
	router.GET("/metrics/pool", poolInfo.GetMetricsPool)     // To WebGUI
	router.GET("/metrics/power/day", GetMetricsPowerDay)     // To WebGUI // Info pulled from prometheus
	router.GET("/metrics/power/month", GetMetricsPowerMonth) // To WebGUI // Info pulled from prometheus
	router.GET("/miner/pool", minerInfo.GetMinerPool)        // To WebGUI // Info pulled from poolinfo.json

	router.POST("/amps", powerInfo.PostAmps) // From serial converter
	router.POST("/battery", postBattery)
	router.POST("/bms/current", powerInfo.PostBMSCurrent) // From serial converter
	router.POST("/bms/soc", powerInfo.PostBmsSoc)         // From serial converter
	router.POST("/bms/voltage", powerInfo.PostBmsVoltage) // From serial converter

	/* ----- TODO ----- */
	router.POST("/miner/pool", miner.PostMinerPool) // From WebGUI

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

func getBattery(ctx *gin.Context) {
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

// TODO: add internal get request for data from prometheus
func GetMetricsPowerDay(ctx *gin.Context) {
	ctx.JSON(200, gin.H{
		"PLACEHOLDER": "NEED TO PULL FROM PROM",
	})
}

// TODO: add internal get request for data from prometheus
func GetMetricsPowerMonth(ctx *gin.Context) {
	ctx.JSON(200, gin.H{
		"PLACEHOLDER": "NEED TO PULL FROM PROM",
	})
}

func (mi *MinerInfo) GetMinerPool(ctx *gin.Context) {
	pools, err := ReadPoolJSON()
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	mi.Passwd = pools.Passwd
	mi.Pool = pools.URL
	mi.Worker = pools.Worker

	ctx.JSON(200, gin.H{
		"passwd": mi.Passwd,
		"pool":   mi.Pool,
		"worker": mi.Worker,
	})
}

func (p *PowerInfo) PostAmps(ctx *gin.Context) {
	if err := ctx.BindJSON(&p.Amps); err != nil {
		fmt.Println(err)
		return
	}
	fmt.Printf("AMPS: %.02f\n", p.Amps)
	ctx.IndentedJSON(200, p.Amps)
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
	var minerinfo MinerInfo
	var poolInfo PoolsJSON

	if err := ctx.BindJSON(&poolInfo); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	body, err := json.Marshal(minerinfo)
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	// NOTE: this could be inline
	poolInfo.Passwd = minerinfo.Passwd
	poolInfo.URL = minerinfo.Pool
	poolInfo.Worker = minerinfo.Worker

	if err := WritePoolJSON(&poolInfo); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	res, err := http.Post(fmt.Sprintf("http://%s:4028/pool", m.IP), "application/json", bytes.NewBuffer(body))
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.IndentedJSON(200, gin.H{"message": res.Status})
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
