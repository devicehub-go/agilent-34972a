package protocol

import (
	"fmt"
	"strconv"
	"strings"
)

// Reads the value from a single channel
func (d *Agilent34972A) ReadChannel(channel int) (float64, error) {
	values, err := d.ReadChannels([]int{channel})
	if err != nil {
		return 0, err
	}
	return values[channel], nil
}

// Reads the value of multiple channels
func (d *Agilent34972A) ReadChannels(channels []int) (map[int]float64, error) {
	if len(channels) == 0 {
		return nil, fmt.Errorf("no channels informed")
	}

	items := make([]string, len(channels))
	for i, channel := range channels {
		items[i] = strconv.Itoa(channel)
	}

	response, err := d.Query(strings.Join([]string{
		"FORMat:READing:CHANnel ON",
		":FORMat:READing:TIME OFF",
		":FORMat:READing:UNIT OFF",
		":FORMat:READing:ALARm OFF",
		":ROUTe:SCAN (@" + strings.Join(items, ",") + ")",
		":TRIGger:SOURce IMMediate",
		":TRIGger:COUNt 1",
		":READ?",
	}, ";"))
	if err != nil {
		return nil, err
	}

	fields := strings.Split(strings.TrimSpace(string(response)), ",")
	if len(fields)%2 != 0 {
		return nil, fmt.Errorf("unexpected response: %q", response)
	}

	values := make(map[int]float64, len(channels))
	for i := 0; i < len(fields); i += 2 {
		value, err := strconv.ParseFloat(strings.TrimSpace(fields[i]), 64)
		if err != nil {
			return nil, fmt.Errorf("invalid value in response %q: %w", response, err)
		}
		channel, err := strconv.Atoi(strings.TrimSpace(fields[i+1]))
		if err != nil {
			return nil, fmt.Errorf("invalid channel in response %q: %w", response, err)
		}
		values[channel] = value
	}

	for _, channel := range channels {
		if _, ok := values[channel]; !ok {
			return nil, fmt.Errorf("no reading for channel %d", channel)
		}
	}
	return values, nil
}
