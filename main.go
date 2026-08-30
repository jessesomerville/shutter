package main

import (
	"machine"
	"time"
)

func main() {
	if err := run(); err != nil {
		println(err.Error())
		return
	}
}

func run() error {
	left, err := newLens(machine.GP16, machine.GP17, machine.PWM0)
	if err != nil {
		return err
	}
	right, err := newLens(machine.GP14, machine.GP15, machine.PWM7)
	if err != nil {
		return err
	}

	for {
		right.clear()
		left.opaque()
		time.Sleep(time.Second)
		left.clear()
		right.opaque()
		time.Sleep(time.Second)
	}
}

const (
	// PWM frequency used to toggle the AC wave.
	// Must be a multiple of 144 to prevent DC bias in the lens.
	carrierFreqHz        = 576
	period        uint64 = 1_000_000_000 / carrierFreqHz
)

var (
	pinCfg = machine.PinConfig{
		Mode: machine.PinOutput,
	}
	pwmCfg = machine.PWMConfig{
		Period: period,
	}
)

type lens struct {
	A, B uint8
	PWM  pwm
}

func newLens(a, b machine.Pin, p pwm) (*lens, error) {
	a.Configure(pinCfg)
	b.Configure(pinCfg)
	if err := p.Configure(pwmCfg); err != nil {
		return nil, err
	}

	chA, _ := p.Channel(a)
	chB, _ := p.Channel(b)

	return &lens{chA, chB, p}, nil
}

func (l *lens) opaque() {
	halfDuty := l.PWM.Top() / 2

	l.PWM.Set(l.A, halfDuty)
	l.PWM.SetInverting(l.B, true)
	l.PWM.Set(l.B, halfDuty)
}

func (l *lens) clear() {
	l.PWM.Set(l.A, 0)
	l.PWM.SetInverting(l.B, false)
	l.PWM.Set(l.B, 0)
}

type pwm interface {
	Configure(machine.PWMConfig) error
	Channel(machine.Pin) (uint8, error)
	Set(uint8, uint32)
	SetInverting(uint8, bool)
	Top() uint32
}
