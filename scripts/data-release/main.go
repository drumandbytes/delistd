// Copyright the Delistd contributors.
// SPDX-License-Identifier: MIT

// Command data-release reviews, signs and publishes the lists in data/ on the
// maintainer's computer. See docs/data-releases.md.
//
// Run an installed copy (go install ./scripts/data-release), never `go run`
// from a fresh pull: whoever can change the code that runs can take the key.
package main

import (
	"bufio"
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/drumandbytes/delistd/internal/broker"
	"github.com/drumandbytes/delistd/internal/dataset"
)

var errUsage = errors.New(`usage: data-release <command> [flags]

  sign       review what changed since the last release, sign it and publish it
  pending    list what a new release would change, as Markdown; print nothing when up to date
  keygen     make a key: the private key goes to stdout (pipe it to pbcopy), the public one to stderr
  check-key  say whether the stored key is one Delistd trusts`)

func main() {
	if err := run(os.Args[1:], os.Stdin, os.Stdout, os.Stderr); err != nil {
		fmt.Fprintln(os.Stderr, "data-release:", err)
		os.Exit(1)
	}
}

func run(args []string, in io.Reader, out, errOut io.Writer) error {
	if len(args) == 0 {
		return errUsage
	}
	o := options{in: in, out: out, now: time.Now}
	fs := flag.NewFlagSet(args[0], flag.ContinueOnError)
	fs.SetOutput(errOut)
	fs.StringVar(&o.dir, "dir", ".", "a delistd checkout")
	fs.StringVar(&o.ref, "ref", "origin/main", "what to release")
	fs.StringVar(&o.keyCmd, "key-cmd", "kp-env delistd-data", "command that prints the private key")
	fs.StringVar(&o.repo, "repo", "drumandbytes/delistd-data", "repository to publish in")
	fs.StringVar(&o.base, "previous", "", "URL of the folder with the last release (default: the latest one in --repo, through gh)")
	fs.StringVar(&o.outDir, "out", "", "write the signed files to this folder and publish nothing")
	fs.StringVar(&o.revoke, "revoke", "", "comma-separated key ids to revoke (needs the backup key)")
	if err := fs.Parse(args[1:]); err != nil {
		return err
	}
	switch args[0] {
	case "sign":
		return o.sign(context.Background())
	case "pending":
		return o.pending(context.Background())
	case "keygen":
		return keygen(out, errOut)
	case "check-key":
		return o.checkKey()
	}
	return errUsage
}

type options struct {
	dir, ref, keyCmd, repo, base, outDir, revoke string

	in  io.Reader
	out io.Writer
	now func() time.Time
}

func (o options) printf(format string, args ...any) { _, _ = fmt.Fprintf(o.out, format, args...) }

func (o options) sign(ctx context.Context) error {
	if o.ref == "origin/main" {
		if _, err := o.git("fetch", "--quiet", "origin", "main"); err != nil {
			return err
		}
	}
	commit, err := o.git("rev-parse", "--verify", o.ref+"^{commit}")
	if err != nil {
		return err
	}
	m := dataset.Manifest{SourceCommit: strings.TrimSpace(string(commit)), IssuedAt: o.now().UTC().Truncate(time.Second)}
	if o.revoke != "" {
		m.RevokedKeys = strings.Split(o.revoke, ",")
	}
	files, err := o.lists(m.SourceCommit)
	if err != nil {
		return err
	}
	if err := broker.CheckLists(files); err != nil {
		return err
	}

	prev, old, err := o.latest(ctx)
	switch {
	case errors.Is(err, dataset.ErrNoRelease):
		o.printf("No earlier release found, so every entry counts as new.\n")
	case err != nil:
		return fmt.Errorf("last release: %w", err)
	case !m.IssuedAt.After(prev.IssuedAt) && o.revoke == "":
		return fmt.Errorf("the last release is dated %s, which is not before now; check this computer's clock", prev.IssuedAt)
	default:
		o.printf("Last release: %s (%.12s)\n", prev.IssuedAt.Format(time.DateTime), prev.SourceCommit)
		if prev.SHA256 == files.Hash() && o.revoke == "" {
			o.printf("Nothing changed since. Nothing to release.\n")
			return nil
		}
	}
	changes, err := dataset.Diff(old, files)
	if err != nil {
		return err
	}
	o.review(m, changes)

	o.printf("\nSign and publish this? [y/N] ")
	answer, _ := bufio.NewReader(o.in).ReadString('\n')
	if strings.ToLower(strings.TrimSpace(answer)) != "y" {
		return errors.New("not signed")
	}
	key, id, err := o.key()
	if err != nil {
		return err
	}
	manifest, bundle, err := dataset.Build(files, m, key)
	if err != nil {
		return err
	}
	// what a client will do, before anyone else can
	got, _, err := dataset.Verify(manifest, dataset.TrustedKeys(), nil)
	if err != nil {
		return fmt.Errorf("the signed release does not verify: %w", err)
	}
	if len(got.RevokedKeys) != len(m.RevokedKeys) {
		return errors.New("clients would ignore the revocation: only the backup key can revoke, and only the active one")
	}
	if _, err := got.Open(bundle); err != nil {
		return err
	}
	o.printf("Signed with key %s.\n", id)
	return o.publish(m, manifest, bundle, len(changes))
}

// latest fetches and verifies the last release. It goes through gh, which can
// also read the repository while it is private.
func (o options) latest(ctx context.Context) (dataset.Manifest, dataset.Files, error) {
	client := dataset.Client{HTTP: &http.Client{Timeout: time.Minute}, Base: o.base, Now: o.now}
	if o.base != "" {
		return client.Latest(ctx)
	}
	// listing first keeps "none yet" apart from a failed download
	list := exec.CommandContext(ctx, "gh", "release", "list", "--repo", o.repo, "--exclude-drafts", "--limit", "1", "--json", "tagName", "--jq", ".[].tagName") //nolint:gosec // no shell; the maintainer's own flags
	list.Stderr = os.Stderr
	tags, err := list.Output()
	if err != nil {
		return dataset.Manifest{}, dataset.Files{}, fmt.Errorf("gh release list: %w", err)
	}
	if len(strings.TrimSpace(string(tags))) == 0 {
		return dataset.Manifest{}, dataset.Files{}, dataset.ErrNoRelease
	}
	dir, err := os.MkdirTemp("", "delistd-data-")
	if err != nil {
		return dataset.Manifest{}, dataset.Files{}, err
	}
	defer func() { _ = os.RemoveAll(dir) }()
	get := exec.CommandContext(ctx, "gh", "release", "download", "--repo", o.repo, "--dir", dir, "--pattern", dataset.ManifestName, "--pattern", dataset.BundleName) //nolint:gosec // no shell; the maintainer's own flags
	get.Stderr = os.Stderr
	if err := get.Run(); err != nil {
		return dataset.Manifest{}, dataset.Files{}, fmt.Errorf("gh release download: %w", err)
	}
	client.HTTP = &http.Client{Transport: http.NewFileTransport(http.Dir(dir))}
	client.Base = "file:///"
	return client.Latest(ctx)
}

// maxPending keeps the reminder inside GitHub's issue limit of 65,536 characters.
const maxPending = 60_000 // bytes

// pending is the CI reminder: what is on main but not released yet.
func (o options) pending(ctx context.Context) error {
	files, err := o.lists(o.ref)
	if err != nil {
		return err
	}
	_, old, err := o.latest(ctx)
	if err != nil && !errors.Is(err, dataset.ErrNoRelease) {
		return fmt.Errorf("last release: %w", err)
	}
	changes, err := dataset.Diff(old, files)
	if err != nil || len(changes) == 0 {
		return err
	}
	routes := dataset.Routes(changes)
	o.printf("`main` has list changes that are not released yet (%d, %d of them to addresses and links). Users get them after `data-release sign` (docs/data-releases.md).\n", len(changes), len(routes))
	if len(routes) == 0 {
		return nil
	}
	o.printf("\n```\n")
	size := 0
	for i, c := range routes {
		line := strings.ReplaceAll(c.String(), "```", "` ` `") + "\n"
		if size += len(line); size > maxPending {
			o.printf("and %d more\n", len(routes)-i)
			break
		}
		o.printf("%s", line)
	}
	o.printf("```\n")
	return nil
}

// review prints every address and link that changed, in full, and counts the rest.
func (o options) review(m dataset.Manifest, changes []dataset.Change) {
	o.printf("This release: %.12s\n", m.SourceCommit)
	if len(m.RevokedKeys) > 0 {
		o.printf("REVOKES: %s\n", strings.Join(m.RevokedKeys, ", "))
	}
	routes := dataset.Routes(changes)
	o.printf("\nAddresses and links that changed (%d). These decide where personal data goes:\n", len(routes))
	for _, c := range routes {
		o.printf("  %s\n", c)
	}
	o.printf("\nOther changes (%d):\n", len(changes)-len(routes))
	for _, c := range changes {
		if !c.Route {
			o.printf("  %s/%s %s\n", c.List, c.Entry, c.Field)
		}
	}
}

func (o options) publish(m dataset.Manifest, manifest, bundle []byte, changes int) error {
	dir := o.outDir
	if dir == "" {
		tmp, err := os.MkdirTemp("", "delistd-data-")
		if err != nil {
			return err
		}
		defer func() { _ = os.RemoveAll(tmp) }()
		dir = tmp
	}
	mf, bf := filepath.Join(dir, dataset.ManifestName), filepath.Join(dir, dataset.BundleName)
	if err := errors.Join(os.WriteFile(mf, manifest, 0o600), os.WriteFile(bf, bundle, 0o600)); err != nil {
		return err
	}
	if o.outDir != "" {
		o.printf("Wrote %s and %s. Nothing was published.\n", mf, bf)
		return nil
	}
	tag := "data-" + m.IssuedAt.Format("20060102-150405")
	notes := fmt.Sprintf("%d changes. Built from https://github.com/drumandbytes/delistd/tree/%s/data", changes, m.SourceCommit)
	cmd := exec.Command("gh", "release", "create", tag, mf, bf, "--repo", o.repo, "--title", m.IssuedAt.Format(time.DateOnly), "--notes", notes, "--latest") //nolint:gosec // no shell; the maintainer's own flags
	cmd.Stdout, cmd.Stderr = o.out, os.Stderr
	return cmd.Run()
}

func (o options) lists(commit string) (dataset.Files, error) {
	var f dataset.Files
	for name, to := range map[string]*[]byte{
		"brokers.yaml": &f.Brokers, "brokers-verified.yaml": &f.BrokersVerified,
		"social.yaml": &f.Social, "authorities.yaml": &f.Authorities,
	} {
		b, err := o.git("show", commit+":data/"+name)
		if err != nil {
			return f, err
		}
		*to = b
	}
	return f, nil
}

func (o options) git(args ...string) ([]byte, error) {
	cmd := exec.Command("git", append([]string{"-C", o.dir}, args...)...) //nolint:gosec // no shell; the maintainer's own flags
	cmd.Stderr = os.Stderr
	b, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("git %s: %w", args[0], err)
	}
	return b, nil
}

// a 32-byte seed in base64, wherever it sits in the key command's output
var seed = regexp.MustCompile(`[A-Za-z0-9+/]{43}=`)

// key asks the password manager for the private key. It stays in this process:
// not in the environment, a file or an argument.
func (o options) key() (ed25519.PrivateKey, string, error) {
	words := strings.Fields(o.keyCmd)
	if len(words) == 0 {
		return nil, "", errors.New("--key-cmd is empty")
	}
	cmd := exec.Command(words[0], words[1:]...) //nolint:gosec // the command the maintainer names
	cmd.Stderr = os.Stderr
	raw, err := cmd.Output()
	if err != nil {
		return nil, "", fmt.Errorf("%s: %w", words[0], err)
	}
	found := seed.FindAll(raw, -1)
	if len(found) != 1 {
		return nil, "", fmt.Errorf("%q printed %d keys, want 1", o.keyCmd, len(found))
	}
	b, err := base64.StdEncoding.DecodeString(string(found[0]))
	if err != nil {
		return nil, "", errors.New("the stored key is damaged")
	}
	k := ed25519.NewKeyFromSeed(b)
	return k, dataset.KeyID(k.Public().(ed25519.PublicKey)), nil
}

func (o options) checkKey() error {
	_, id, err := o.key()
	if err != nil {
		return err
	}
	for i, k := range dataset.TrustedKeys() {
		if dataset.KeyID(k) == id {
			o.printf("Key %s is trusted (number %d of %d; the last is the backup).\n", id, i+1, len(dataset.TrustedKeys()))
			return nil
		}
	}
	return fmt.Errorf("key %s is not in internal/dataset/keys.go", id)
}

func keygen(out, errOut io.Writer) error {
	if f, ok := out.(*os.File); ok {
		if st, err := f.Stat(); err == nil && st.Mode()&os.ModeCharDevice != 0 {
			return errors.New("refusing to show a private key on screen; use: data-release keygen | pbcopy")
		}
	}
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return err
	}
	if _, err := fmt.Fprintf(errOut, "Public key: %s\nKey id:     %s\n", base64.StdEncoding.EncodeToString(pub), dataset.KeyID(pub)); err != nil {
		return err
	}
	_, err = fmt.Fprint(out, base64.StdEncoding.EncodeToString(priv.Seed()))
	return err
}
