package socket

import (
	"fmt"

	"github.com/GridlessCompute/epicapi"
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

	ctx.IndentedJSON(200, gin.H{"message": "success"})
}

func (p *PowerInfo) PostBMSCurrent(ctx *gin.Context) {
	p.Lock()
	defer p.Unlock()
	if err := ctx.BindJSON(&p.BMSAmps); err != nil {
		fmt.Println(err)
		return
	}

	ctx.IndentedJSON(200, p.BMSAmps)
}

func (p *PowerInfo) PostBmsSoc(ctx *gin.Context) {
	p.Lock()
	defer p.Unlock()
	if err := ctx.BindJSON(&p.BMSSoc); err != nil {
		fmt.Println(err)
		return
	}

	ctx.IndentedJSON(200, p.BMSSoc)
}

func (p *PowerInfo) PostBmsVoltage(ctx *gin.Context) {
	p.Lock()
	defer p.Unlock()
	if err := ctx.BindJSON(&p.BMSVoltage); err != nil {
		fmt.Println(err)
		return
	}

	ctx.IndentedJSON(200, p.BMSVoltage)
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

	if err := WriteBattInfo(&value); err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, gin.H{"message": "success"})
}
