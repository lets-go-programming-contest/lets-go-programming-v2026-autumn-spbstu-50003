package wifi_test

import (
	"fmt"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

const (
	interfacesArgIndex = 0
	errorArgIndex      = 1
)

type wifiHandleMock struct {
	mock.Mock
}

func (m *wifiHandleMock) Interfaces() ([]*wifi.Interface, error) {
	called := m.Called()

	var ifaces []*wifi.Interface

	if parsed, ok := called.Get(interfacesArgIndex).([]*wifi.Interface); ok {
		ifaces = parsed
	}

	if err := called.Error(errorArgIndex); err != nil {
		return ifaces, fmt.Errorf("mock interfaces: %w", err)
	}

	return ifaces, nil
}
