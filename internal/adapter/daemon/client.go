package daemon

import (
	"fmt"
	"gitlab.com/defenestra-software/go-adw-kit/i18n"

	"github.com/godbus/dbus/v5"

	"defenestra.io/chassis/internal/core/port"
)

type Client struct {
	conn *dbus.Conn
	obj  dbus.BusObject
}

var _ port.DriverMutator = (*Client)(nil)

func NewClient() (*Client, error) {
	conn, err := dbus.SystemBus()
	if err != nil {
		return nil, fmt.Errorf("connecting to system bus: %w", err)
	}

	obj := conn.Object(dbusName, dbus.ObjectPath(dbusPath))

	return &Client{
		conn: conn,
		obj:  obj,
	}, nil
}

func callErr(op string, err error) error {
	if ue, ok := i18n.DecodeUserError(err.Error()); ok {
		return ue
	}
	return fmt.Errorf("%s: %w", op, err)
}

func IsAvailable() bool {
	conn, err := dbus.SystemBus()
	if err != nil {
		return false
	}

	obj := conn.Object(dbusName, dbus.ObjectPath(dbusPath))
	var reply string
	err = obj.Call(dbusInterface+".Ping", 0).Store(&reply)
	return err == nil
}

func (c *Client) Unbind(deviceID string, busType string) error {
	call := c.obj.Call(dbusInterface+".Unbind", 0, deviceID, busType)
	if call.Err != nil {
		return callErr("unbind", call.Err)
	}
	return nil
}

func (c *Client) Bind(deviceID string, driverName string) error {
	call := c.obj.Call(dbusInterface+".Bind", 0, deviceID, driverName)
	if call.Err != nil {
		return callErr("bind", call.Err)
	}
	return nil
}

func (c *Client) DriverProbe(deviceID string) error {
	call := c.obj.Call(dbusInterface+".DriverProbe", 0, deviceID)
	if call.Err != nil {
		return callErr("driver probe", call.Err)
	}
	return nil
}

func (c *Client) LoadModule(moduleName string) error {
	call := c.obj.Call(dbusInterface+".LoadModule", 0, moduleName)
	if call.Err != nil {
		return callErr("load module", call.Err)
	}
	return nil
}

func (c *Client) UnloadModule(moduleName string) error {
	call := c.obj.Call(dbusInterface+".UnloadModule", 0, moduleName)
	if call.Err != nil {
		return callErr("unload module", call.Err)
	}
	return nil
}

func (c *Client) Ping() error {
	var reply string
	err := c.obj.Call(dbusInterface+".Ping", 0).Store(&reply)
	if err != nil {
		return fmt.Errorf("ping: %w", err)
	}
	return nil
}

func (c *Client) ReadSMART(blockDevice string) (string, error) {
	var jsonData string
	err := c.obj.Call(dbusInterface+".ReadSMARTWithIdentifiers", 0, blockDevice).Store(&jsonData)
	if err != nil {
		return "", callErr("read SMART", err)
	}
	return jsonData, nil
}

func (c *Client) ReadSystemInfo() (string, error) {
	var jsonData string
	err := c.obj.Call(dbusInterface+".ReadSystemInfoWithIdentifiers", 0).Store(&jsonData)
	if err != nil {
		return "", callErr("read system info", err)
	}
	return jsonData, nil
}

func (c *Client) DumpVBIOS(pciAddress string) ([]byte, error) {
	var data []byte
	err := c.obj.Call(dbusInterface+".DumpVBIOS", 0, pciAddress).Store(&data)
	if err != nil {
		return nil, callErr("dump VBIOS", err)
	}
	return data, nil
}

func (c *Client) Close() error {
	if c.conn != nil {
		return c.conn.Close()
	}
	return nil
}
