// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

package dataset

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
)

// releaseKeys are the public keys a release may be signed with, in rising rank:
// the active key, then the backup, which can revoke it (docs/data-releases.md).
// With none, `delistd update` refuses
// every release.
//
// TODO: add the two real keys before 4.0 ships.
var releaseKeys = []string{}

// TrustedKeys returns the keys this binary accepts, in rising rank.
func TrustedKeys() []ed25519.PublicKey { return trusted() }

var trusted = builtInKeys // SetTrustedKeys

func builtInKeys() []ed25519.PublicKey {
	var out []ed25519.PublicKey
	for _, s := range releaseKeys {
		k, err := ParsePublicKey(s)
		if err != nil {
			panic(err) // a typo in releaseKeys; TestReleaseKeysParse catches it
		}
		out = append(out, k)
	}
	return out
}

// ParsePublicKey reads a base64 public key.
func ParsePublicKey(s string) (ed25519.PublicKey, error) {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil || len(b) != ed25519.PublicKeySize {
		return nil, fmt.Errorf("not a public key: %q", s)
	}
	return b, nil
}
