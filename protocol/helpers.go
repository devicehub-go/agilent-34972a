package protocol

import (
	"fmt"
	"strconv"
	"strings"
)

// Returns the first error of the instrument error queue, if any
func (d *Agilent34972A) CheckError() error {
	response, err := d.Query("SYSTem:ERRor?")
	if err != nil {
		return err
	}
	text := strings.TrimSpace(string(response))
	if !strings.HasPrefix(text, "+0,") {
		return fmt.Errorf("instrument error: %s", text)
	}
	return nil
}

// Writes "<command> <value>,(@channel)" and checks for errors
func (d *Agilent34972A) set(channel int, command string, value any) error {
	if err := d.WriteSequence([]string{
		"*CLS",
		fmt.Sprintf("%s %v,(@%d)", command, value, channel),
	}); err != nil {
		return err
	}
	return d.CheckError()
}

// Queries "<command>? (@channel)"
func (d *Agilent34972A) get(channel int, command string) (string, error) {
	response, err := d.Query(fmt.Sprintf("%s? (@%d)", command, channel))
	if err != nil {
		return "", err
	}
	return strings.Trim(strings.TrimSpace(string(response)), `"`), nil
}

func (d *Agilent34972A) getFloat(channel int, command string) (float64, error) {
	response, err := d.get(channel, command)
	if err != nil {
		return 0, err
	}
	return strconv.ParseFloat(response, 64)
}

// Builds "SENSe:<current function of the channel>:<parameter>"
func (d *Agilent34972A) senseCommand(channel int, parameter string) (string, error) {
	function, err := d.GetFunction(channel)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("SENSe:%s:%s", function, parameter), nil
}

func onOff(enabled bool) string {
	if enabled {
		return "ON"
	}
	return "OFF"
}
