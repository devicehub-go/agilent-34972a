package protocol

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

type Function string

type Transducer string

type VoltageConfig struct {
	Range     float64
	NPLC      float64
	Delay     float64
	AutoZero  bool
	AutoRange bool
}

const (
	VoltageDC    Function = "VOLT"
	VoltageAC    Function = "VOLT:AC"
	CurrentDC    Function = "CURR" // 34901A: channels 21 and 22 only
	CurrentAC    Function = "CURR:AC"
	Resistance   Function = "RES"
	Resistance4W Function = "FRES"
	Temperature  Function = "TEMP"
	Frequency    Function = "FREQ"
	Period       Function = "PER"

	Thermocouple Transducer = "TC"
	RTD          Transducer = "RTD"
	RTD4W        Transducer = "FRTD"
	Thermistor   Transducer = "THER"
)

// Sets the measurement function
func (d *Agilent34972A) SetFunction(channel int, function Function) error {
	return d.set(channel, "SENSe:FUNCtion", `"`+string(function)+`"`)
}

// Gets the measurement function
func (d *Agilent34972A) GetFunction(channel int) (Function, error) {
	response, err := d.get(channel, "SENSe:FUNCtion")
	return Function(response), err
}

// Sets the integration time (DC, resistance and temperature)
// Valid values: 0.02, 0.2, 1, 2, 10, 20, 100 and 200
func (d *Agilent34972A) SetNPLC(channel int, nplc float64) error {
	command, err := d.senseCommand(channel, "NPLC")
	if err != nil {
		return err
	}
	return d.set(channel, command, nplc)
}

// Gets the integration time
func (d *Agilent34972A) GetNPLC(channel int) (float64, error) {
	command, err := d.senseCommand(channel, "NPLC")
	if err != nil {
		return 0, err
	}
	return d.getFloat(channel, command)
}

// Sets the range value (voltage, current and resistance)
func (d *Agilent34972A) SetRange(channel int, value float64) error {
	command, err := d.senseCommand(channel, "RANGe")
	if err != nil {
		return err
	}
	return d.set(channel, command, value)
}

// Gets the range value
func (d *Agilent34972A) GetRange(channel int) (float64, error) {
	command, err := d.senseCommand(channel, "RANGe")
	if err != nil {
		return 0, err
	}
	return d.getFloat(channel, command)
}

// Sets the auto range state
func (d *Agilent34972A) SetAutoRange(channel int, enabled bool) error {
	command, err := d.senseCommand(channel, "RANGe:AUTO")
	if err != nil {
		return err
	}
	return d.set(channel, command, onOff(enabled))
}

// Gets the auto range state
func (d *Agilent34972A) GetAutoRange(channel int) (bool, error) {
	command, err := d.senseCommand(channel, "RANGe:AUTO")
	if err != nil {
		return false, err
	}
	response, err := d.get(channel, command)
	return response == "1", err
}

// Sets the auto zero state
func (d *Agilent34972A) SetAutoZero(channel int, enabled bool) error {
	return d.set(channel, "SENSe:ZERO:AUTO", onOff(enabled))
}

// Gets the auto zero state
func (d *Agilent34972A) GetAutoZero(channel int) (bool, error) {
	response, err := d.get(channel, "SENSe:ZERO:AUTO")
	return response == "1", err
}

// Sets the delay in seconds between closing the relay and measuring (0 to 60)
func (d *Agilent34972A) SetChannelDelay(channel int, seconds float64) error {
	return d.set(channel, "ROUTe:CHANnel:DELay", seconds)
}

// Gets the delay in seconds between closing the relay and measuring
func (d *Agilent34972A) GetChannelDelay(channel int) (float64, error) {
	return d.getFloat(channel, "ROUTe:CHANnel:DELay")
}

// For DC voltage channels only
func (d *Agilent34972A) GetVoltageConfigs(channels []int) (map[int]VoltageConfig, error) {
	sorted := slices.Clone(channels)
	slices.Sort(sorted)

	items := make([]string, len(sorted))
	for i, ch := range sorted {
		items[i] = strconv.Itoa(ch)
	}
	list := "(@" + strings.Join(items, ",") + ")"

	commands := []string{
		"SENSe:VOLTage:DC:RANGe?",
		"SENSe:VOLTage:DC:NPLC?",
		"ROUTe:CHANnel:DELay?",
		"SENSe:ZERO:AUTO?",
		"SENSe:VOLTage:DC:RANGe:AUTO?",
	}
	results := make([][]float64, len(commands))

	for i, command := range commands {
		response, err := d.Query(command + " " + list)
		if err != nil {
			return nil, err
		}
		fields := strings.Split(strings.TrimSpace(string(response)), ",")
		if len(fields) != len(sorted) {
			return nil, fmt.Errorf("unexpected response to %s: %q", command, response)
		}
		for _, field := range fields {
			value, err := strconv.ParseFloat(field, 64)
			if err != nil {
				return nil, err
			}
			results[i] = append(results[i], value)
		}
	}

	configs := make(map[int]VoltageConfig, len(sorted))
	for i, ch := range sorted {
		configs[ch] = VoltageConfig{
			Range:     results[0][i],
			NPLC:      results[1][i],
			Delay:     results[2][i],
			AutoZero:  results[3][i] == 1,
			AutoRange: results[4][i] == 1,
		}
	}
	return configs, nil
}
