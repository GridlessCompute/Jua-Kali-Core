package socket

import (
	"bluecollarCore/src/config"
	"io"
	"net"
	"os"
	"sync"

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

	Message struct {
		Message float64 `json:"message"`
		ID      string  `json:"id"`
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
	battInfo *config.BatteryInfo,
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

func NewListener(conf config.SocketConf) (net.Listener, error) {
	listener, err := net.Listen("unix", conf.SocketFile)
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
	battInfo *config.BatteryInfo,
	conf config.SocketConf,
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
