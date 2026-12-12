// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

//go:build !linux && !darwin && !windows

package config

func readMachineID() (string, error) { return "", errNoMachineID }
