package socket

import (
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

	for _, m := range msg.Message {
		switch m.Channel {
		// NOTE: Machine 1
		case 0:
			p.CurrentOne = m.Value
		case 1:
			p.CurrentTwo = m.Value

		// NOTE: Machine 2
		case 2:
			p.CurrentThree = m.Value
		case 3:
			p.Voltage = m.Value

		// NOTE: Machine 3
		case 4:
			fmt.Printf("%s - %v\n", m.Name, m.Value)
		case 5:
			fmt.Printf("%s - %v\n", m.Name, m.Value)

		// NOTE: Machine 4
		case 6:
			fmt.Printf("%s - %v\n", m.Name, m.Value)
		case 7:
			fmt.Printf("%s - %v\n", m.Name, m.Value)

		// NOTE: Unused
		case 8:
			fmt.Printf("%s - %v\n", m.Name, m.Value)
		case 9:
			fmt.Printf("%s - %v\n", m.Name, m.Value)
		case 10:
			fmt.Printf("%s - %v\n", m.Name, m.Value)
		case 11:
			fmt.Printf("%s - %v\n", m.Name, m.Value)

		// NOTE: +12V
		case 12:
			fmt.Printf("%s - %v\n", m.Name, m.Value)

		// NOTE: +24V
		case 13:
			fmt.Printf("%s - %v\n", m.Name, m.Value)

		// NOTE: +36V
		case 14:
			fmt.Printf("%s - %v\n", m.Name, m.Value)

		// NOTE: +48V
		case 15:
			fmt.Printf("%s - %v\n", m.Name, m.Value)
		default:
			fmt.Printf("Unrecognized ID\n")
		}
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

type PoolStruct struct {
	Param struct {
		Coin           string           `json:"coin"`
		StratumConfigs []StratumConfigs `json:"stratum_configs"`
		UniqueID       bool             `json:"unique_id"`
	} `json:"param"`
	Password string `json:"password"`
}

type StratumConfigs struct {
	Login    string `json:"login"`
	Password string `json:"password"`
	Pool     string `json:"pool"`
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

	stratConf := StratumConfigs{
		Login:    poolInfo.Worker,
		Password: poolInfo.Passwd,
		Pool:     poolInfo.URL,
	}

	conf := PoolStruct{}
	conf.Param.Coin = "BTC"
	conf.Param.StratumConfigs = []StratumConfigs{stratConf}
	conf.Param.UniqueID = true
	conf.Password = "letmein"

	json, err := json.Marshal(conf)
	if err != nil {
		fmt.Println(err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	res, err := http.Post(fmt.Sprintf("http://%s:4028/coin", m.IP), "application/json", bytes.NewReader(json))
	if err != nil {
		fmt.Println(err)
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.IndentedJSON(res.StatusCode, gin.H{"message": "success"})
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
