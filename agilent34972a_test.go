package agilent34972a_test

import (
	"fmt"
	"testing"
	"time"

	agilent34972a "github.com/devicehub-go/agilent-34972a"
	"github.com/devicehub-go/unicomm"
	"github.com/devicehub-go/unicomm/protocol/unicommtcp"
)

func TestReadChannels(t *testing.T) {
	mult := agilent34972a.New(unicomm.Options{
		Protocol: unicomm.TCP,
		TCP: unicommtcp.TCPOptions{
			Host:         "192.168.1.150",
			Port:         5025,
			ReadTimeout:  10 * time.Second,
			WriteTimeout: 10 * time.Second,
		},
	})
	if err := mult.Connect(); err != nil {
		t.Fatalf("error on connect: %v", err)
	}
	defer mult.Disconnect()

	channels := []int{
		101, 102, 103, 104,
		105, 106, 107, 108,
		109, 110, 111, 112,
		113, 114, 115,
	}

	/*for _, ch := range channels {
		if err := mult.SetFunction(ch, protocol.VoltageDC); err != nil {
			t.Fatalf("[channel-%02d] error set function: %v", ch, err)
		}
		if err := mult.SetRange(ch, 10); err != nil {
			t.Fatalf("[channel-%02d] error set range: %v", ch, err)
		}
		if err := mult.SetNPLC(ch, 0.2); err != nil {
			t.Fatalf("[channel-%02d] error set NLPC: %v", ch, err)
		}
		if err := mult.SetAutoZero(ch, false); err != nil {
			t.Fatalf("[channel-%02d] error set auto zero: %v", ch, err)
		}
		if err := mult.SetChannelDelay(ch, 0); err != nil {
			t.Fatalf("[channel-%02d] error set delay: %v", ch, err)
		}
	}*/

	ini := time.Now()
	readings, err := mult.ReadChannels(channels)
	if err != nil {
		t.Fatalf("error on read channels: %v", err)
	}
	for ch, value := range readings {
		fmt.Printf("Channel %d: %f\n", ch, value)
	}
	fmt.Println(mult.GetVoltageConfigs(channels))
	fmt.Println("Time elapsed: ", time.Since(ini))
}
