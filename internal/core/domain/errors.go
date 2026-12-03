package domain

import "gitlab.com/defenestra-software/go-adw-kit/i18n"

// Userf so a refusal crosses D-Bus translatable.
var (
	ErrDeviceNotFound   error = i18n.Userf("device not found")
	ErrPermissionDenied error = i18n.Userf("permission denied by policy")
	ErrDeviceBusy       error = i18n.Userf("device is busy")
	ErrDriverNotFound   error = i18n.Userf("driver not found")
	ErrInvalidPath      error = i18n.Userf("invalid device path")
	ErrModuleLoadFailed error = i18n.Userf("failed to load kernel module")
	ErrDriverNotBound   error = i18n.Userf("no driver is currently bound to this device")
)

type OperationError struct {
	Op       string
	DeviceID string
	Err      error
}

func (e *OperationError) Error() string {
	return e.Op + " " + e.DeviceID + ": " + e.Err.Error()
}

func (e *OperationError) Unwrap() error {
	return e.Err
}
