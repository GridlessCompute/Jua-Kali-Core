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

type VoltageArr struct {
	Voltages [100]float64
}

func VoltageControlBMS(batteryVoltage float64, miner *epicapi.EpicApi) error {
	if err := miner.Post.Tune(
		calculateFrequencyFromBattVoltage(batteryVoltage),
		batteryVoltage,
	); err != nil {
		return fmt.Errorf("failed to set frequency and voltage to control board: %w", err)
	}

	return nil
}

func VoltageControlLeadAcid(voltages VoltageArr, miner *epicapi.EpicApi) error {
	avgVoltage := ClockAvgVoltage(voltages)
	voltageDelta := avgVoltage - voltages.Voltages[len(voltages.Voltages)-1]

	switch {
	case voltageDelta > 0.5:
		mining, err := checkMinerState(miner)
		if err != nil {
			return fmt.Errorf("error in voltage control Pb: %v", err)
		}

		if mining {
			newFrequency := calculateFrequencyFromBattVoltage(avgVoltage)
			if err := miner.Post.Tune(newFrequency, avgVoltage); err != nil {
				return fmt.Errorf("error while setting new voltage: %v", err)
			}
		}
	case voltageDelta < -0.5:
		if err := miner.Post.Miner(false); err != nil {
			return fmt.Errorf("error trying to stop mining: %v", err)
		}
	}
	return nil
}

func ClockAvgVoltage(voltages VoltageArr) float64 {
	var total float64

	for _, voltage := range voltages.Voltages {
		total += voltage
	}

	return (total / float64(len(voltages.Voltages)))
}

func checkMinerState(miner *epicapi.EpicApi) (bool, error) {
	res, err := miner.Get.Hashrate()
	if err != nil {
		return false, fmt.Errorf("error getting miner summary: %v", err)
	}

	for _, hb := range res {
		var total float64 = 0.0

		for _, v := range hb.Total {
			total += v
		}

		if total > 0 {
			return true, nil
		}
	}

	return false, nil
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
