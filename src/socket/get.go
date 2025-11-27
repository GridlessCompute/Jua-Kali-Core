package socket

import (
	"github.com/gin-gonic/gin"
)

func GetBattery(ctx *gin.Context) {
	battInfo, err := ReadBattInfo()
	if err != nil {
		ctx.JSON(500, gin.H{"error": err.Error()})
		return
	}

	ctx.JSON(200, battInfo)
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

func (s *Status) GetStatus(ctx *gin.Context) {
	// Need to break this out into a FN that can pull the actual states or those states get pushed here
	ctx.JSON(200, gin.H{
		"network":  s.Network,
		"internal": s.Internal,
		"hardware": s.Hardware,
	})
}
