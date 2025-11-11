package socket

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"

	"github.com/GridlessCompute/epicapi"
	"github.com/gin-gonic/gin"
)

const SOCKET_PATH = "/tmp/bluecollar.sock"

type Status struct {
	Network  bool
	Internal bool
	Hardware bool
}

type PoolInfo struct {
	Uptime           float64
	LastWorkTime     float64
	WorkReceived     float64
	AcceptedShares   float64
	RejectedShares   float64
	SubmittedShares  float64
	LastAcceptedTime float64
}

type PowerInfo struct {
	Amps    float64
	Soc     float64
	Voltage float64
	Current float64
}

type MinerInfo struct {
	Passwd string
	Pool   string
	Worker string
}

type Miner struct {
	IP    string
	Miner *epicapi.EpicApi
}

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
	router.GET("/metrics/pool", poolInfo.GetMetricsPool)     // To WebGUI
	router.GET("/metrics/power/day", GetMetricsPowerDay)     // To WebGUI // Info pulled from prometheus
	router.GET("/metrics/power/month", GetMetricsPowerMonth) // To WebGUI // Info pulled from prometheus
	router.GET("/miner/pool", minerInfo.GetMinerPool)        // To WebGUI // Info pulled from poolinfo.json

	router.POST("/amps", powerInfo.PostAmps)              // From serial converter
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

func SocketServer(poolInfo *PoolInfo, powerInfo *PowerInfo, status *Status, minerInfo *MinerInfo, incomingMiner *epicapi.EpicApi, minerIP string) error {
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
	// NOTE: placeholder still need to pull from poolinfo.json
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
	minerinfo := MinerInfo{}
	if err := ctx.BindJSON(&minerinfo); err != nil {
		fmt.Println(err)
		return
	}

	body, err := json.Marshal(minerinfo)
	if err != nil {
		fmt.Println(err)
	}

	// TODO: Write Info to poolInfo.json and send command to miner
	// WARN: Need to implement /pools for epicapi
	// HACK: doing it manualy

	res, err := http.Post(fmt.Sprintf("http://%s:4028/pool", m.IP), "application/json", bytes.NewBuffer(body))

	ctx.IndentedJSON(200, gin.H{"message": res.Status})
}
