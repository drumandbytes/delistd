// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Package dataset holds the lists that change without an app release (brokers,
// account checklist, authorities): the copy built into the binary, and signed
// releases of it (docs/data-releases.md).
package dataset

import (
	"bytes"
	"compress/gzip"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"slices"
	"time"
)

// Schema is the release layout this build reads. Fields may be added to the
// lists within a schema; a new required field or enum value needs a new one.
const Schema = 1

const (
	ManifestName = "manifest.json"
	BundleName   = "bundle.json.gz"

	maxManifest = 64 << 10
	maxBundle   = 8 << 20
	maxContent  = 32 << 20

	// maxFuture bounds how far ahead a stolen key could date a release to
	// block the ones that follow it.
	maxFuture = 48 * time.Hour

	// signed along with the manifest, so the signature is good for nothing else
	signingContext = "delistd-data-v1\n"
)

// Files are the raw YAML lists, as in data/.
type Files struct {
	Brokers         []byte `json:"brokers"`
	BrokersVerified []byte `json:"brokers_verified"`
	Social          []byte `json:"social"`
	Authorities     []byte `json:"authorities"`
}

func (f Files) content() []byte {
	b, _ := json.Marshal(f) // four byte slices cannot fail
	return b
}

// Hash identifies the lists, whichever way they arrived.
func (f Files) Hash() string {
	sum := sha256.Sum256(f.content())
	return hex.EncodeToString(sum[:])
}

// Manifest describes one release. IssuedAt orders releases.
type Manifest struct {
	Schema       int       `json:"schema"`
	IssuedAt     time.Time `json:"issued_at"`
	SourceCommit string    `json:"source_commit"`
	// SHA256 is Files.Hash, over the uncompressed lists.
	SHA256 string `json:"sha256"`
	// RevokedKeys are key ids no longer accepted. Clients remember them.
	// Verify keeps only those the signer outranks.
	RevokedKeys []string `json:"revoked_keys,omitempty"`
}

type signature struct {
	Key string `json:"key"`
	Sig []byte `json:"sig"`
}

// envelope carries the manifest as bytes, so what is verified is exactly what is parsed.
type envelope struct {
	Payload    []byte      `json:"payload"`
	Signatures []signature `json:"signatures"`
}

// KeyID is the short name of a public key.
func KeyID(k ed25519.PublicKey) string {
	sum := sha256.Sum256(k)
	return hex.EncodeToString(sum[:8])
}

var compression = gzip.BestCompression // SetTrustedKeys

// Build signs files as a release and returns the two files to publish.
func Build(files Files, m Manifest, keys ...ed25519.PrivateKey) (manifest, bundle []byte, err error) {
	m.Schema, m.SHA256 = Schema, files.Hash()
	payload, err := json.Marshal(m)
	if err != nil {
		return nil, nil, err
	}
	env := envelope{Payload: payload}
	for _, k := range keys {
		env.Signatures = append(env.Signatures, signature{KeyID(k.Public().(ed25519.PublicKey)), ed25519.Sign(k, signed(payload))})
	}
	if manifest, err = json.Marshal(env); err != nil {
		return nil, nil, err
	}
	var buf bytes.Buffer
	zw, _ := gzip.NewWriterLevel(&buf, compression)
	if _, err := zw.Write(files.content()); err != nil {
		return nil, nil, err
	}
	if err := zw.Close(); err != nil {
		return nil, nil, err
	}
	return manifest, buf.Bytes(), nil
}

func signed(payload []byte) []byte { return append([]byte(signingContext), payload...) }

var (
	// ErrSignature: no trusted, unrevoked key signed the manifest. Never overridable.
	ErrSignature = errors.New("the release is not signed by a Delistd key")
	// ErrNewerFormat: the release needs a later Delistd.
	ErrNewerFormat = errors.New("this release needs a newer version of Delistd")
	ErrNoKeys      = errors.New("this build has no release keys, so it cannot check signed lists")
)

// Verify checks the signature against trusted and returns the manifest and the
// id of the key that signed it. Ids in revoked are not accepted.
//
// Trusted keys are in rising rank, and a release can revoke only keys below its
// signer's. The backup key can so revoke a stolen active key, but a thief with
// the active key cannot revoke the backup first.
func Verify(raw []byte, trusted []ed25519.PublicKey, revoked []string) (Manifest, string, error) {
	var m Manifest
	if len(trusted) == 0 {
		return m, "", ErrNoKeys
	}
	if len(raw) > maxManifest {
		return m, "", errors.New("the release manifest is too large")
	}
	var env envelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return m, "", fmt.Errorf("the release manifest is damaged: %w", err)
	}
	signer, below, ids := "", 0, make([]string, len(trusted))
	for i, k := range trusted {
		id := KeyID(k)
		ids[i] = id
		if !slices.Contains(revoked, id) && slices.ContainsFunc(env.Signatures, func(s signature) bool {
			return s.Key == id && ed25519.Verify(k, signed(env.Payload), s.Sig)
		}) {
			signer, below = id, i
		}
	}
	if signer == "" {
		return m, "", ErrSignature
	}
	if err := json.Unmarshal(env.Payload, &m); err != nil {
		return m, "", fmt.Errorf("the release manifest is damaged: %w", err)
	}
	m.RevokedKeys = slices.DeleteFunc(m.RevokedKeys, func(id string) bool { return !slices.Contains(ids[:below], id) })
	if m.Schema > Schema {
		return m, signer, ErrNewerFormat
	}
	if m.Schema < 1 || m.IssuedAt.IsZero() || m.SHA256 == "" {
		return m, signer, errors.New("the release manifest is incomplete")
	}
	return m, signer, nil
}

// Open unpacks a bundle and checks it against its verified manifest.
func (m Manifest) Open(bundle []byte) (Files, error) {
	var f Files
	if len(bundle) > maxBundle {
		return f, errors.New("the release is too large")
	}
	zr, err := gzip.NewReader(bytes.NewReader(bundle))
	if err != nil {
		return f, fmt.Errorf("the release is damaged: %w", err)
	}
	content, err := io.ReadAll(io.LimitReader(zr, maxContent+1))
	if err != nil {
		return f, fmt.Errorf("the release is damaged: %w", err)
	}
	if len(content) > maxContent {
		return f, errors.New("the release is too large")
	}
	if sum := sha256.Sum256(content); hex.EncodeToString(sum[:]) != m.SHA256 {
		return f, errors.New("the lists do not match the signed manifest")
	}
	if err := json.Unmarshal(content, &f); err != nil {
		return f, fmt.Errorf("the release is damaged: %w", err)
	}
	return f, nil
}
