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
	CLOCK_JUMP  = 20
	MAX_CLOCK   = 700
	MAX_VOLTAGE = 13.5
	MIN_CLOCK   = 300
	MIN_VOLTAGE = 11.5
)

type ControlConf struct {
	ClockJump  float64 `json:"clockjump"`
	MinClock   float64 `json:"minclock"`
	MaxClock   float64 `json:"maxclock"`
	MinVoltage float64 `json:"minvoltage"`
	MaxVoltage float64 `json:"maxvoltage"`
}

type Control struct {
	LastMinerFrequency   float64
	TargetMinerFrequency float64
	VoltageArr           []float64
	Conf                 ControlConf
	LastMinerPOST        time.Time
	Miner                *epicapi.EpicApi
}

func NewControl(controlConf ControlConf, miner *epicapi.EpicApi) *Control {
	initFreq, err := getCurrentClock(miner)
	if err != nil {
		fmt.Printf("Could not get current miner Frequency defaulting to 300: %v\n", err)
	}

	if initFreq == 0.0 {
		initFreq = 300.0
	}

	return &Control{
		LastMinerFrequency: initFreq,
		Conf:               controlConf,
		LastMinerPOST:      time.Now(),
		Miner:              miner,
	}
}

func (c *Control) freqPID() float64 {
	delta := c.TargetMinerFrequency - c.LastMinerFrequency
	delta = delta * 0.75
	newFreq := c.LastMinerFrequency + delta

	newFreq = newFreq / 10

	switch {
	case newFreq > 0:
		newFreq = math.Ceil(newFreq)
	case newFreq < 0:
		newFreq = math.Floor(newFreq)
	}

	newFreq = newFreq * 10

	fmt.Printf("PID frequency: %f\n", newFreq)

	return newFreq
}

func getCurrentClock(miner *epicapi.EpicApi) (float64, error) {
	sum, err := miner.Get.Summary()
	if err != nil {
		return 0, err
	}

	for _, hb := range sum.HBs {
		return hb.CoreClockAvg, nil
	}

	return 0, nil
}

func (c *Control) VoltageControlSimple(voltage float64) error {
	c.TargetMinerFrequency = c.calculateFrequencyFromVoltage(voltage)

	var (
		newFreq           = c.freqPID()
		hasVoltageChanged = c.LastMinerFrequency != newFreq
		isMachinePending  = time.Since(c.LastMinerPOST) > time.Duration(45*time.Second)
		isBelowMinVoltage = voltage < c.Conf.MinVoltage
		minerState        = false
	)

	state, err := c.checkMinerState()
	if err != nil {
		return fmt.Errorf("error while checking miner state: %w", err)
	}

	switch state {
	case 0:
		minerState = false
	case 1:
		minerState = true
	case 2:
		isMachinePending = true
		c.LastMinerPOST = time.Now()
	}

	if isBelowMinVoltage {
		fmt.Println("Current Voltage is below Minimum Voltage...")

		if !minerState {
			fmt.Println("Machine Is Already Off...")
			return nil
		}

		fmt.Println("Machine Is On, Turning Off...")
		if err := c.Miner.Post.Miner(false); err != nil {
			return fmt.Errorf("error trying to stop mining: %v", err)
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
		fmt.Println("Machine Mining State Is False, Turning On Mining...")
		c.LastMinerPOST = time.Now()
		if err := c.Miner.Post.Miner(true); err != nil {
			return fmt.Errorf("error trying to start mining: %w", err)
		}
		return nil
	}

	fmt.Println("Setting New Frequency...")
	c.LastMinerPOST = time.Now()
	c.LastMinerFrequency = newFreq
	if err := c.Miner.Post.Tune(newFreq, voltage); err != nil {
		return fmt.Errorf("error trying to set newFreq: %w", err)
	}

	return nil
}

func (c *Control) calcAvgVoltage() float64 {
	var total float64

	for _, voltage := range c.VoltageArr {
		total += voltage
	}

	return (total / float64(len(c.VoltageArr)))
}

func (c *Control) checkMinerState() (int, error) {
	/// 0 -> off
	/// 1 -> mining
	/// 2 -> adjusting
	res, err := c.Miner.Get.Summary()
	if err != nil {
		return 0, fmt.Errorf("error getting miner summary: %v", err)
	}

	if res.Status.OperatingState == "Idling" {
		fmt.Println("Machine is idle")
		return 0, nil
	}

	if res.Status.OperatingState == "AdjustingClockVoltage" {
		fmt.Println("Machine is adjusting")
		return 2, nil
	}

	fmt.Printf("Machine state is Currently: %s\n", res.Status.OperatingState)
	return 1, nil
}

func (c *Control) rollingVoltage(v float64) {
	c.VoltageArr = append(c.VoltageArr, v)
	if len(c.VoltageArr) > 100 {
		excess := len(c.VoltageArr) - 100
		c.VoltageArr = c.VoltageArr[excess:]
	}
}

func (c *Control) calculateFrequencyFromVoltage(battVoltage float64) float64 {
	switch {
	case battVoltage <= c.Conf.MinVoltage:
		fmt.Println("Voltage too low, turning off...")
		return 0.0
	case battVoltage >= c.Conf.MaxVoltage:
		fmt.Println("Capable of max voltage...")
		return c.Conf.MaxClock
	default:
		var (
			delta     float64
			frequency float64
		)
		// Find the delta between current voltage and the base voltage
		// Divide the delta by 0.10 to get the ammount of voltage steps
		// Round off the value to make life easy
		delta = battVoltage - c.Conf.MinVoltage
		delta = delta / 0.10
		delta = math.Round(delta)
		// Calc additional voltage based on delta
		// add the base clock to calculated value to get new frequency
		frequency = c.Conf.ClockJump * delta
		frequency = frequency + c.Conf.MinClock

		// Cleaning
		frequency = min(frequency, c.Conf.MaxClock)
		frequency = max(frequency, c.Conf.MinClock)

		fmt.Printf("New Frequency target is: %f\n", frequency)

		return frequency
	}
}

func togglePinOutput(state bool, pin int) error {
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
