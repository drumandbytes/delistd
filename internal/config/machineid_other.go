//go:build !linux && !darwin && !windows

package config

func readMachineID() (string, error) { return "", errNoMachineID }
