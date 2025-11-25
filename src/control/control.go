package control

import (
	"fmt"
	"math"
	"os/exec"
	"strconv"
	"time"

	"github.com/GridlessCompute/epicapi"
)

const (
	CLOCK_JUMP  = 40
	MAX_CLOCK   = 700
	MAX_VOLTAGE = 13.0
	MIN_CLOCK   = 250
	MIN_VOLTAGE = 11.0
)

type ControlConf struct {
	ClockJump  float64 `json:"clockjump"`
	MinClock   float64 `json:"minclock"`
	MaxClock   float64 `json:"maxclock"`
	MinVoltage float64 `json:"minvoltage"`
	MaxVoltage float64 `json:"maxvoltage"`
}

type Control struct {
	LastMinerFrequency float64
	Conf               ControlConf
	LastMinerPOST      time.Time
	Miner              *epicapi.EpicApi
}

var VoltageArr []float64

func NewControl(controlConf ControlConf, miner *epicapi.EpicApi) *Control {
	return &Control{
		LastMinerFrequency: 0.0,
		Conf:               controlConf,
		LastMinerPOST:      time.Now(),
		Miner:              miner,
	}
}

func TogglePinOutput(state bool, pin int) error {
	var power int = 0
	if state {
		power = 1
	}

	cmd := exec.Command("gpio", "-g", strconv.Itoa(pin), strconv.Itoa(power))
	if err := cmd.Run(); err != nil {
		return fmt.Errorf("error running GPIO command: %w", err)
	}

	return nil
}

func (c *Control) VoltageControlLeadAcidSimple(voltage float64) error {
	var (
		newFreq           = calculateFrequencyFromBattVoltage(voltage)
		hasVoltageChanged = c.LastMinerFrequency != newFreq
		isMachinePending  = time.Since(c.LastMinerPOST) > time.Duration(45*time.Second)
		isBelowMinVoltage = voltage < c.Conf.MinVoltage
	)

	minerState, err := checkMinerState(c.Miner)
	if err != nil {
		return fmt.Errorf("error while checking miner state: %w", err)
	}

	if isBelowMinVoltage {
		fmt.Println("Current Voltage is below Minimum Voltage...")

		if !minerState {
			fmt.Println("Machine Is Already Off...")
		}

		fmt.Println("Machine Is On, Turning Off...")
		if err := c.Miner.Post.Miner(false); err != nil {
			return fmt.Errorf("error trying to stop mining: %v", err)
		}

		fmt.Println("Turning off Direct Power To Hashboard...")
		if err := TogglePinOutput(false, 26); err != nil {
			return fmt.Errorf("gpio err: %w", err)
		}

		return nil
	}

	if !hasVoltageChanged {
		fmt.Println("No New Frequency To Set...")
		return nil
	}

	if isMachinePending {
		fmt.Println("Machine Still Pending, Waiting...")
		return nil
	}

	if !minerState {
		fmt.Println("Turning on Direct Power To Hashboard...")
		if err := TogglePinOutput(true, 26); err != nil {
			return fmt.Errorf("gpio err: %w", err)
		}

		fmt.Println("Machine Mining State Is False, Turning On Mining...")
		c.LastMinerPOST = time.Now()
		if err := c.Miner.Post.Miner(true); err != nil {
			return fmt.Errorf("error trying to start mining: %w", err)
		}
		return nil
	}

	fmt.Println("Setting New Frequency...")
	c.LastMinerPOST = time.Now()
	if err := c.Miner.Post.Tune(newFreq, voltage); err != nil {
		return fmt.Errorf("error trying to set newFreq: %w", err)
	}

	return nil
}

func RollingVoltage(v float64, arr []float64) {
	VoltageArr = append(VoltageArr, v)
	if len(VoltageArr) > 100 {
		excess := len(VoltageArr) - 100
		VoltageArr = VoltageArr[excess:]
	}
}

func CalcAvgVoltage(voltages *[]float64) float64 {
	var total float64

	for _, voltage := range *voltages {
		total += voltage
	}

	return (total / float64(len(VoltageArr)))
}

func VoltageControlLeadAcid(voltages []float64, minVoltage float64, miner *epicapi.EpicApi) error {
	var (
		avgVoltage   = CalcAvgVoltage(&voltages)
		curVoltage   = voltages[len(voltages)-1]
		voltageDelta = avgVoltage - curVoltage
	)

	switch {
	case curVoltage < minVoltage:
		if err := miner.Post.Miner(false); err != nil {
			return fmt.Errorf("error trying to stop mining: %v", err)
		}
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

func VoltageControlBMS(batteryVoltage float64, miner *epicapi.EpicApi) error {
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
