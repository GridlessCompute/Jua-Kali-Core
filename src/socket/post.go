package socket

import (
	"bluecollarCore/src/config"
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

func (p *PowerInfo) PostSerial(ctx *gin.Context) {
	p.Lock()
	defer p.Unlock()
	var msg Message
	if err := ctx.BindJSON(&msg); err != nil {
		fmt.Println(err)
		ctx.JSON(500, gin.H{"message": err.Error()})
		return
	}

	switch msg.ID {
	case "0":
		p.CurrentOne = msg.Message
	case "1":
		p.CurrentTwo = msg.Message
	case "2":
		p.CurrentThree = msg.Message
	case "3":
		p.Voltage = msg.Message
	}

	ctx.JSON(200, gin.H{"message": "success"})
}

func (p *PowerInfo) PostBMSCurrent(ctx *gin.Context) {
	p.Lock()
	defer p.Unlock()
	if err := ctx.BindJSON(&p.BMSAmps); err != nil {
		fmt.Println(err)
		return
	}

	ctx.JSON(200, p.BMSAmps)
}

func (p *PowerInfo) PostBmsSoc(ctx *gin.Context) {
	p.Lock()
	defer p.Unlock()
	if err := ctx.BindJSON(&p.BMSSoc); err != nil {
		fmt.Println(err)
		return
	}

	ctx.JSON(200, p.BMSSoc)
}

func (p *PowerInfo) PostBmsVoltage(ctx *gin.Context) {
	p.Lock()
	defer p.Unlock()
	if err := ctx.BindJSON(&p.BMSVoltage); err != nil {
		fmt.Println(err)
		return
	}

	ctx.JSON(200, p.BMSVoltage)
}

func (m *Miner) PostMinerPool(ctx *gin.Context) {
	var poolInfo config.PoolsJSON

	if err := ctx.BindJSON(&poolInfo); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if err := config.WritePoolJSON(&poolInfo); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	stratConf := config.MinerStratumConfig{
		Login:    poolInfo.Worker,
		Password: poolInfo.Passwd,
		Pool:     poolInfo.URL,
	}

	conf := config.MinerPoolConfig{}
	conf.Param.Coin = "BTC"
	conf.Param.StratumConfigs = []config.MinerStratumConfig{stratConf}
	conf.Param.UniqueID = true
	conf.Password = "letmein"

	jsonBytes, err := json.Marshal(conf)
	if err != nil {
		fmt.Println(err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	res, err := http.Post(fmt.Sprintf("http://%s:4028/coin", m.IP), "application/json", bytes.NewReader(jsonBytes))
	if err != nil {
		fmt.Println(err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(res.StatusCode, gin.H{"message": "success"})
}

func postBattery(ctx *gin.Context) {
	var value config.BatteryInfo

	if err := ctx.BindJSON(&value); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	if err := config.WriteBattInfo(&value); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{"message": "success"})
}
