package discovery

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const localTTL = 15 * time.Second
const localRefresh = 3 * time.Second
const maxLocalFiles = 1024

// RegistryDir is per OS user, independent of individual identity directories.
// A custom cache directory isolates tests and separate local environments.
func RegistryDir() (string, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(cache, "agentcell", "local-discovery-v1"), nil
}

type localRecord struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Port int    `json:"port"`
}

func validLocal(r localRecord) bool {
	return validID(r.ID) && validName(r.Name) && r.Port > 0 && r.Port <= 65535
}

// RegisterLocal advertises only the port of an authenticated 127.0.0.1 listener.
// Each process owns a distinct record; freshness is the file mtime, not trust.
func RegisterLocal(ctx context.Context, dir, id, name string, port int) (func(), error) {
	r := localRecord{ID: id, Name: name, Port: port}
	if !validLocal(r) {
		return nil, errors.New("invalid local discovery record")
	}
	if err := os.MkdirAll(dir, 0700); err != nil {
		return nil, err
	}
	f, err := os.CreateTemp(dir, "cell-*.json")
	if err != nil {
		return nil, err
	}
	path := f.Name()
	err = json.NewEncoder(f).Encode(r)
	if e := f.Close(); err == nil {
		err = e
	}
	if err != nil {
		_ = os.Remove(path)
		return nil, err
	}
	ctx, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		defer os.Remove(path)
		ticker := time.NewTicker(localRefresh)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case now := <-ticker.C:
				// Fail closed if our record is no longer writable. The listener
				// remains secure; the record expires rather than claiming liveness.
				_ = os.Chtimes(path, now, now)
			}
		}
	}()
	return func() { cancel(); <-done }, nil
}

// LocalPeers never dials arbitrary ports while listing. Fresh records are
// unverified hints, including after a crash until the short lease expires.
func LocalPeers(dir, self string, now time.Time) ([]Peer, error) {
	out := make([]Peer, 0)
	f, err := os.Open(dir)
	if errors.Is(err, os.ErrNotExist) {
		return out, nil
	}
	if err != nil {
		return nil, err
	}
	defer f.Close()
	entries, err := f.ReadDir(maxLocalFiles + 1)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, err
	}
	if len(entries) > maxLocalFiles {
		return nil, errors.New("local discovery directory limit exceeded")
	}
	for _, e := range entries {
		if !strings.HasPrefix(e.Name(), "cell-") || !strings.HasSuffix(e.Name(), ".json") || !e.Type().IsRegular() {
			continue
		}
		st, err := e.Info()
		if err != nil || !st.Mode().IsRegular() || st.Size() > 4096 {
			continue
		}
		age := now.Sub(st.ModTime())
		if age < -time.Second || age >= localTTL {
			continue
		}
		file, err := os.Open(filepath.Join(dir, e.Name()))
		if err != nil {
			continue
		}
		b, err := io.ReadAll(io.LimitReader(file, 4097))
		file.Close()
		var r localRecord
		if err != nil || len(b) > 4096 || json.Unmarshal(b, &r) != nil || !validLocal(r) || r.ID == self {
			continue
		}
		out = append(out, Peer{ID: r.ID, Name: r.Name, Addresses: []string{"127.0.0.1"}, Port: r.Port, Access: "mtls", Source: "local", Trust: "unverified", LastSeen: st.ModTime(), ExpiresAt: st.ModTime().Add(localTTL)})
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].ID == out[j].ID {
			return out[i].LastSeen.After(out[j].LastSeen)
		}
		return out[i].ID < out[j].ID
	})
	if len(out) > maxPeers {
		out = out[:maxPeers]
	}
	return out, nil
}
