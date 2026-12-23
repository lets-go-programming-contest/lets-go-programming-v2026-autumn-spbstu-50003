package wifi_test

import (
	"errors"
	"fmt"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

var (
	errInvalidInterfacesType = errors.New("unexpected interfaces return type")
	errInterfacesCallFailed  = errors.New("interfaces call failed")
)

type MockWiFiHandle struct {
	mock.Mock
}

func (m *MockWiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	callArgs := m.Called()

	var list []*wifi.Interface

	if rawVal := callArgs.Get(0); rawVal != nil {
		casted, ok := rawVal.([]*wifi.Interface)
		if !ok {
			return nil, fmt.Errorf("%w: %T", errInvalidInterfacesType, rawVal)
		}

		list = casted
	}

	if err := callArgs.Error(1); err != nil {
		return list, fmt.Errorf("%w: %w", errInterfacesCallFailed, err)
	}

	return list, nil
}
