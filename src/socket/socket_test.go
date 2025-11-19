package socket_test

import (
	"bluecollarCore/src/socket"
	"github.com/gin-gonic/gin"
	"testing"
)

func TestMiner_PostMinerPool(t *testing.T) {
	tests := []struct {
		name string // description of this test case
		// Named input parameters for target function.
		ctx *gin.Context
	}{
		// TODO: Add test cases.
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// TODO: construct the receiver type.
			var m socket.Miner
			m.PostMinerPool(tt.ctx)
		})
	}
}
