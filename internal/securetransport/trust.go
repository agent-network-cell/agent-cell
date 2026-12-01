// Package securetransport implements explicit fingerprint pairing and pinned mutual TLS.
package securetransport

import (
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/agent-network-cell/agent-cell/internal/skills"
)

const permission = "echo\n"

// Store contains one local, explicitly authorized Echo permission per fingerprint.
// Local filesystem access is the administrative trust boundary.
type Store struct{ Dir string }

func ID(key ed25519.PublicKey) string {
	sum := sha256.Sum256(key)
	return "sha256:" + hex.EncodeToString(sum[:])
}

func ValidID(id string) bool {
	if len(id) != 71 || !strings.HasPrefix(id, "sha256:") || strings.ToLower(id) != id {
		return false
	}
	_, err := hex.DecodeString(id[7:])
	return err == nil
}
func (s Store) path(id string) (string, error) {
	if !ValidID(id) {
		return "", errors.New("invalid peer fingerprint")
	}
	return filepath.Join(s.Dir, "trust", id[7:]+".echo"), nil
}
func (s Store) Allow(id string) error {
	p, err := s.path(id)
	if err != nil {
		return err
	}
	if err = os.MkdirAll(filepath.Dir(p), 0700); err != nil {
		return err
	}
	f, err := os.OpenFile(p, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if errors.Is(err, os.ErrExist) {
		if s.Allowed(id) {
			return nil
		}
		return errors.New("invalid existing permission file")
	}
	if err != nil {
		return err
	}
	_, err = io.WriteString(f, permission)
	if err == nil {
		err = f.Sync()
	}
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		_ = os.Remove(p)
	}
	return err
}
func (s Store) Allowed(id string) bool {
	p, err := s.path(id)
	if err != nil {
		return false
	}
	f, err := os.Open(p)
	if err != nil {
		return false
	}
	defer f.Close()
	st, err := f.Stat()
	if err != nil || !st.Mode().IsRegular() || st.Size() != int64(len(permission)) {
		return false
	}
	b, err := io.ReadAll(io.LimitReader(f, int64(len(permission)+1)))
	return err == nil && string(b) == permission
}
func (s Store) Revoke(id string) error {
	p, err := s.path(id)
	if err != nil {
		return err
	}
	// Remove all extra grants before removing the pairing. Local administrative
	// commands must be serialized; re-pairing does not resurrect old grants.
	for _,skill:=range skills.List(){
		if skill.ID!="echo"{
			if err:=s.RevokeSkill(id,skill.ID);err!=nil{return err}
		}
	}
	err = os.Remove(p)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}
func (s Store) List() ([]string, error) {
	out := make([]string, 0)
	entries, err := os.ReadDir(filepath.Join(s.Dir, "trust"))
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".echo") {
			continue
		}
		id := "sha256:" + strings.TrimSuffix(e.Name(), ".echo")
		if !s.Allowed(id) {
			return nil, fmt.Errorf("invalid permission record %q", e.Name())
		}
		out = append(out, id)
	}
	return out, nil
}
