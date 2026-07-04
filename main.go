package main

import (
	"device/rp"
	"fmt"
	"machine"
	"time"
)

func main() {
	if err := run(); err != nil {
		panic(err)
	}
}

// Configure PWM for 144hz (Period in ns: 1,000,000,000 / 144 = 6944444)
var cfg = machine.PWMConfig{
	Period: 6944444,
}

func run() error {
	configurePWM(0, machine.GPIO16, machine.GPIO17)
	configurePWM(7, machine.GPIO14, machine.GPIO15)

	isOpaque := true

	for {
		if isOpaque {
			// Out of phase: Set B_INV bit (Bit 5) on Slice 7 Control/Status Register
			rp.PWM.CH7_CSR.SetBits(rp.PWM_CH7_CSR_B_INV)
			rp.PWM.CH0_CSR.ClearBits(rp.PWM_CH0_CSR_B_INV)
		} else {
			// In phase: Clear B_INV bit
			rp.PWM.CH7_CSR.ClearBits(rp.PWM_CH7_CSR_B_INV)
			rp.PWM.CH0_CSR.SetBits(rp.PWM_CH0_CSR_B_INV)
		}

		isOpaque = !isOpaque
		time.Sleep(500 * time.Millisecond)
	}
}

func configurePWM(slice int, a, b machine.Pin) error {
	pwm := machine.PWM0
	if slice == 7 {
		pwm = machine.PWM7
	}
	pwm.Configure(cfg)

	chA, err := pwm.Channel(a)
	if err != nil {
		return fmt.Errorf("failed to configure GPIO%d: %v", a, err)
	}
	chB, err := pwm.Channel(b)
	if err != nil {
		return fmt.Errorf("failed to configure GPIO%d: %v", b, err)
	}
	level := pwm.Top() / 2
	pwm.Set(chA, level)
	pwm.Set(chB, level)
	return nil
}
