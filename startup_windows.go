package main

import (
	"errors"
	"os"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

const runKey = `Software\Microsoft\Windows\CurrentVersion\Run`
const startupName = "FocusIsland"

var errStartup = errors.New("无法管理登录启动项，请检查权限或其他版本的启动项")

func startupCommand() (string, error) {
	path, err := os.Executable()
	if err != nil {
		return "", errStartup
	}
	cmd := `"` + path + `"`
	chars, err := windows.UTF16FromString(cmd)
	if err != nil || len(chars) > 260 {
		return "", errStartup
	}
	return cmd, nil
}

type startupKey interface {
	GetStringValue(string) (string, uint32, error)
	SetStringValue(string, string) error
	DeleteValue(string) error
}

func startupEnabled(k startupKey, cmd string) (bool, error) {
	value, kind, err := k.GetStringValue(startupName)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil || kind != registry.SZ || !strings.EqualFold(value, cmd) {
		return false, errStartup
	}
	return true, nil
}

func updateStartup(k startupKey, cmd string, enable bool) error {
	current, err := startupEnabled(k, cmd)
	if err != nil || current == enable {
		return err
	}
	if enable {
		err = k.SetStringValue(startupName, cmd)
	} else {
		err = k.DeleteValue(startupName)
	}
	if err != nil {
		return errStartup
	}
	return nil
}

func (a *App) Startup() (bool, error) {
	cmd, err := startupCommand()
	if err != nil {
		return false, err
	}
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, registry.QUERY_VALUE)
	if errors.Is(err, registry.ErrNotExist) {
		return false, nil
	}
	if err != nil {
		return false, errStartup
	}
	defer k.Close()
	return startupEnabled(k, cmd)
}

func (a *App) SetStartup(enable bool) error {
	cmd, err := startupCommand()
	if err != nil {
		return err
	}
	const access = registry.QUERY_VALUE | registry.SET_VALUE
	k, err := registry.OpenKey(registry.CURRENT_USER, runKey, access)
	if errors.Is(err, registry.ErrNotExist) {
		if !enable {
			return nil
		}
		k, _, err = registry.CreateKey(registry.CURRENT_USER, runKey, access)
	}
	if err != nil {
		return errStartup
	}
	defer k.Close()
	return updateStartup(k, cmd, enable)
}
