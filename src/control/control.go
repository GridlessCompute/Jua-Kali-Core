package control

import (
	"fmt"
	"math"

	"github.com/GridlessCompute/epicapi"
)

const (
	CLOCK_JUMP  = 40
	MAX_CLOCK   = 700
	MAX_VOLTAGE = 13.0
	MIN_CLOCK   = 250
	MIN_VOLTAGE = 11.0
)

/*
# BASIC STRUCTURE
- Will run as a goroutine
1) every 30(?) seconds this func will be called
2) based off the base of 300MHz @ 11.5V, add 50MHz per 0.1V from 11.5V
*/

func VoltageControl(batteryVoltage float64, miner *epicapi.EpicApi) error {
	if err := miner.Post.Tune(
		calculateFrequencyFromBattVoltage(batteryVoltage),
		batteryVoltage,
	); err != nil {
		return fmt.Errorf("failed to set frequency and voltage to control board: %w", err)
	}

	return nil
}

func calculateFrequencyFromBattVoltage(battVoltage float64) float64 {
	fmt.Println(battVoltage)
	switch {
	case battVoltage <= MIN_VOLTAGE:
		return 0.0
	case battVoltage >= MAX_VOLTAGE:
		return MAX_CLOCK
	default:
		var (
			delta     float64
			frequency float64
		)
		// Find the delta between current voltage and the base voltage
		// Divide the delta by 0.10 to get the ammount of voltage steps
		// Round off the value to make life easy
		delta = battVoltage - MIN_VOLTAGE
		delta = delta / 0.10
		delta = math.Round(delta)
		// Calc additional voltage based on delta
		// add the base clock to calculated value to get new frequency
		frequency = CLOCK_JUMP * delta
		frequency = frequency + MIN_CLOCK

		return frequency
	}
}
