package wifi_test

import (
	"fmt"

	"github.com/mdlayher/wifi"
	"github.com/stretchr/testify/mock"
)

type WiFiHandle struct {
	mock.Mock
}

func (_m *WiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	ret := _m.Called()

	var r0 []*wifi.Interface
	if ifaceList, ok := ret.Get(0).([]*wifi.Interface); ok {
		r0 = ifaceList
	}

	err := ret.Error(1)
	if err != nil {
		return r0, fmt.Errorf("mock interfaces: %w", err)
	}

	return r0, nil
}

type testingT interface {
	mock.TestingT
	Cleanup(fn func())
}

func NewWiFiHandle(t testingT) *WiFiHandle {
	handle := &WiFiHandle{
		Mock: mock.Mock{},
	}
	handle.Mock.Test(t)

	t.Cleanup(func() { handle.AssertExpectations(t) })

	return handle
}
