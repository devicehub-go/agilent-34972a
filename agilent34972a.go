package agilent34972a

import (
	"github.com/devicehub-go/agilent-34972a/protocol"
	"github.com/devicehub-go/unicomm"
)

/*
Creates a new instance of Keysight E5061B Network
Analyzer to communicate and control the device
*/
func New(options unicomm.Options) *protocol.Agilent34972A {
	options.Delimiter = "\n"
	return &protocol.Agilent34972A{
		Communication: unicomm.New(options),
	}
}
