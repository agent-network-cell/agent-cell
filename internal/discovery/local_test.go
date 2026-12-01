package discovery

import (
	"context"
	"encoding/json"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestLocalRegistration(t *testing.T) {
	dir := t.TempDir()
	id := testID(2)
	stop, err := RegisterLocal(context.Background(), dir, id, "beta", 9443)
	if err != nil { t.Fatal(err) }
	defer stop()
	now := time.Now()
	got, err := LocalPeers(dir, testID(1), now)
	if err != nil || len(got) != 1 || got[0].Source != "local" || got[0].Trust != "unverified" { t.Fatal(got, err) }
	targets := SecureTargets(got, id, func(_ net.IP) bool { return false })
	if len(targets) != 1 || targets[0] != "https://127.0.0.1:9443" { t.Fatal(targets) }
	got, err = LocalPeers(dir, id, now)
	if err != nil || len(got) != 0 { t.Fatal(got, err) }
	got, err = LocalPeers(dir, "", now.Add(localTTL+time.Second))
	if err != nil || len(got) != 0 { t.Fatal(got, err) }
	stop()
	got, err = LocalPeers(dir, "", time.Now())
	if err != nil || len(got) != 0 { t.Fatal(got, err) }
}

func TestLocalMalformedAndScope(t *testing.T) {
	dir := t.TempDir()
	b, _ := json.Marshal(localRecord{ID: testID(2), Name: "bad", Port: 0})
	if err := os.WriteFile(filepath.Join(dir, "cell-bad.json"), b, 0600); err != nil { t.Fatal(err) }
	got, err := LocalPeers(dir, "", time.Now())
	if err != nil || len(got) != 0 { t.Fatal(got, err) }
	peers := []Peer{
		{ID:testID(2), Access:"mtls", Source:"mdns", Port:9443, Addresses:[]string{"127.0.0.1"}},
		{ID:testID(2), Access:"mtls", Source:"local", Port:9443, Addresses:[]string{"192.168.1.3"}},
	}
	if targets := SecureTargets(peers, testID(2), func(_ net.IP)bool{return true}); len(targets)!=0 {t.Fatal(targets)}
}
