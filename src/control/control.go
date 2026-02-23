package control

import (
	"bluecollarCore/src/socket"
	"fmt"
	"math"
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

type (
	ControlConf struct {
		ClockJump       float64 `json:"clockjump"`
		MinClock        float64 `json:"minclock"`
		MaxClock        float64 `json:"maxclock"`
		MinMinerVoltage float64 `json:"minminervoltage"`
		MaxMinerVoltage float64 `json:"maxminervoltage"`
		BattInfo        *socket.BatteryInfo
	}

	Control struct {
		LastMinerFrequency   float64
		TargetMinerFrequency float64
		VoltageArr           []float64
		Conf                 ControlConf
		LastMinerPOST        time.Time
		Miner                *epicapi.EpicApi
	}
)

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

func (c *Control) VoltageControlSimple(voltageIn float64) error {
	c.rollingVoltage(voltageIn)
	voltage := c.calcAvgVoltage()
	c.TargetMinerFrequency = c.calculateFrequencyFromVoltage(voltage)
	fmt.Printf("Current Voltage: %f | Avg Voltage: %f\n", voltageIn, voltage)

	var (
		newFreq                float64 = c.freqPID()
		hasVoltageChanged      bool    = c.LastMinerFrequency != newFreq
		isMachinePending       bool    = time.Since(c.LastMinerPOST) < time.Duration(45*time.Second)
		isBelowMinMinerVoltage bool    = voltage < c.Conf.MinMinerVoltage
		isBelowMinBattVoltage  bool    = voltage < c.Conf.BattInfo.MinimumVoltage
		isAboveTurnOnVoltage   bool    = voltage > c.Conf.BattInfo.MaximumVoltage
		isVoltageTooLow        bool    = isBelowMinMinerVoltage || isBelowMinBattVoltage
		minerState             bool    = false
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

	switch {
	case isVoltageTooLow:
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

	case !hasVoltageChanged:
		fmt.Println("No New Frequency To Set...")
		return nil

	case isMachinePending:
		fmt.Println("Machine Still Pending, Waiting...")
		return nil

	case !isAboveTurnOnVoltage:
		fmt.Println("Voltage has not yet reached turn on level, waiting...")
		return nil

	case !minerState:
		fmt.Println("Machine Mining State Is False, Turning On Mining...")
		c.LastMinerPOST = time.Now()

		if err := c.Miner.Post.Miner(true); err != nil {
			return fmt.Errorf("error trying to start mining: %w", err)
		}

		return nil

	default:
		fmt.Println("Setting New Frequency...")
		c.LastMinerPOST = time.Now()
		c.LastMinerFrequency = newFreq

		if err := c.Miner.Post.Tune(newFreq, voltage); err != nil {
			return fmt.Errorf("error trying to set newFreq: %w", err)
		}

		return nil
	}

	// if isVoltageTooLow {
	// 	fmt.Println("Current Voltage is below Minimum Voltage...")
	//
	// 	if !minerState {
	// 		fmt.Println("Machine Is Already Off...")
	// 		return nil
	// 	}
	//
	// 	fmt.Println("Machine Is On, Turning Off...")
	// 	if err := c.Miner.Post.Miner(false); err != nil {
	// 		return fmt.Errorf("error trying to stop mining: %v", err)
	// 	}
	//
	// 	return nil
	// }
	//
	// if !hasVoltageChanged {
	// 	fmt.Println("No New Frequency To Set...")
	// 	return nil
	// }
	//
	// if isMachinePending {
	// 	fmt.Println("Machine Still Pending, Waiting...")
	// 	return nil
	// }
	//
	// if !isAboveTurnOnVoltage {
	// 	fmt.Println("Voltage has not yet reached turn on level, waiting...")
	// 	return nil
	// }
	//
	// if !minerState {
	// 	fmt.Println("Machine Mining State Is False, Turning On Mining...")
	// 	c.LastMinerPOST = time.Now()
	// 	if err := c.Miner.Post.Miner(true); err != nil {
	// 		return fmt.Errorf("error trying to start mining: %w", err)
	// 	}
	// 	return nil
	// }
	//
	// fmt.Println("Setting New Frequency...")
	// c.LastMinerPOST = time.Now()
	// c.LastMinerFrequency = newFreq
	// if err := c.Miner.Post.Tune(newFreq, voltage); err != nil {
	// 	return fmt.Errorf("error trying to set newFreq: %w", err)
	// }
	//
	// return nil
}

func (c *Control) calcAvgVoltage() float64 {
	var total float64

	for _, voltage := range c.VoltageArr {
		total += voltage
	}

	return (total / float64(len(c.VoltageArr)))
}

func (c *Control) calculateFrequencyFromVoltage(battVoltage float64) float64 {
	switch {
	case battVoltage <= c.Conf.MinMinerVoltage:
		fmt.Println("Voltage too low, turning off...")
		return 0.0
	case battVoltage >= c.Conf.MaxMinerVoltage:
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
		delta = battVoltage - c.Conf.MinMinerVoltage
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

func (c *Control) rollingVoltage(v float64) {
	c.VoltageArr = append(c.VoltageArr, v)
	if len(c.VoltageArr) > 3 {
		excess := len(c.VoltageArr) - 3
		c.VoltageArr = c.VoltageArr[excess:]
	}
}

// func togglePinOutput(state bool, pin int) error {
// 	var power int = 0
// 	if state {
// 		power = 1
// 	}
//
// 	cmd := exec.Command("gpio", "-g", strconv.Itoa(pin), strconv.Itoa(power))
// 	if err := cmd.Run(); err != nil {
// 		return fmt.Errorf("error running GPIO command: %w", err)
// 	}
//
// 	return nil
// }
