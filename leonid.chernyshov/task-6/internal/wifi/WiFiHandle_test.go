package wifi_test

import (
	wifi "github.com/mdlayher/wifi"
	mock "github.com/stretchr/testify/mock"
)

// WiFiHandle is a mock type for the WiFiHandle interface.
type WiFiHandle struct {
	mock.Mock
}

// Interfaces provides a mock function.
//
//nolint:wrapcheck // mock wrapper
func (_m *WiFiHandle) Interfaces() ([]*wifi.Interface, error) {
	ret := _m.Called()

	if len(ret) == 0 {
		panic("no return value specified for Interfaces")
	}

	var (
		resultInterfaces []*wifi.Interface
		resultError      error
	)

	if rf, ok := ret.Get(0).(func() ([]*wifi.Interface, error)); ok {
		return rf()
	}

	if rf, ok := ret.Get(0).(func() []*wifi.Interface); ok {
		resultInterfaces = rf()
	} else if value := ret.Get(0); value != nil {
		if interfaces, ok := value.([]*wifi.Interface); ok {
			resultInterfaces = interfaces
		}
	}

	if rf, ok := ret.Get(1).(func() error); ok {
		resultError = rf()
	} else {
		resultError = ret.Error(1)
	}

	return resultInterfaces, resultError
}

type mockTestingT interface {
	mock.TestingT
	Cleanup(f func())
}

// NewWiFiHandle creates a new instance of WiFiHandle.
func NewWiFiHandle(t mockTestingT) *WiFiHandle {
	mockHandle := &WiFiHandle{}

	mockHandle.Mock.Test(t)

	t.Cleanup(func() { mockHandle.AssertExpectations(t) })

	return mockHandle
}
