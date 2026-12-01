// Package identity owns the persistent, self-certifying node identity.
package identity

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode"
)

const filename = "identity.json"

type Public struct {
	ID        string `json:"agent_id"`
	Name      string `json:"name"`
	PublicKey []byte `json:"public_key"`
}

type record struct {
	Version int    `json:"version"`
	Name    string `json:"name"`
	Seed    []byte `json:"seed"`
}

func validName(s string) bool {
	if strings.TrimSpace(s) != s || s == "" || len(s) > 128 {
		return false
	}
	for _, r := range s {
		if unicode.IsControl(r) {
			return false
		}
	}
	return true
}

func (r record) public() (Public, error) {
	if r.Version != 1 || len(r.Seed) != ed25519.SeedSize || !validName(r.Name) {
		return Public{}, errors.New("invalid identity record")
	}
	key := ed25519.NewKeyFromSeed(r.Seed).Public().(ed25519.PublicKey)
	sum := sha256.Sum256(key)
	return Public{ID: "sha256:" + hex.EncodeToString(sum[:]), Name: r.Name, PublicKey: key}, nil
}

// Init never overwrites an existing identity. A failed write is removed.
func Init(dir, name string) (Public, error) {
	if !validName(name) {
		return Public{}, errors.New("name must be 1–128 bytes, without control characters or surrounding whitespace")
	}
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		return Public{}, err
	}
	r := record{Version: 1, Name: name, Seed: private.Seed()}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return Public{}, err
	}
	path := filepath.Join(dir, filename)
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return Public{}, fmt.Errorf("create identity: %w", err)
	}
	err = json.NewEncoder(f).Encode(r)
	if err == nil {
		err = f.Sync()
	}
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(path)
		return Public{}, err
	}
	return r.public()
}

func loadRecord(dir string) (record, error) {
	f, err := os.Open(filepath.Join(dir, filename))
	if err != nil {
		return record{}, err
	}
	defer f.Close()
	b, err := io.ReadAll(io.LimitReader(f, 4097))
	if err != nil {
		return record{}, err
	}
	if len(b) > 4096 {
		return record{}, errors.New("identity record too large")
	}
	var r record
	if err := json.Unmarshal(b, &r); err != nil {
		return record{}, err
	}
	if _, err := r.public(); err != nil {
		return record{}, err
	}
	return r, nil
}

// Load returns only public identity metadata.
func Load(dir string) (Public, error) {
	r, err := loadRecord(dir)
	if err != nil {
		return Public{}, err
	}
	return r.public()
}

// LoadKey is internal to the cell runtime. Never log or serialize the returned key.
func LoadKey(dir string) (ed25519.PrivateKey, error) {
	r, err := loadRecord(dir)
	if err != nil {
		return nil, err
	}
	return ed25519.NewKeyFromSeed(r.Seed), nil
}

// Ensure creates an identity only if the existing record is absent. Corrupt
// or unreadable records fail closed and are never silently replaced.
func Ensure(dir,name string) (Public,error) {
	id,err:=Load(dir)
	if err==nil {return id,nil}
	if !errors.Is(err,os.ErrNotExist) {return Public{},err}
	return Init(dir,name)
}
