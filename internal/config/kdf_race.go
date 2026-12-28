// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

//go:build race

package config

// Race-detector builds only, never released: 600,000 rounds under -race made
// the tests take minutes. Such a build cannot open a passphrase-protected
// config written by a normal one.
const pbkdf2Rounds = 1000
