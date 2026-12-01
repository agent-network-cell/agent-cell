package securetransport

import (
	"crypto/ed25519"
	"crypto/rand"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"errors"
	"math/big"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

// Certificate uses the persistent Cell key, with a freshly issued self-signed leaf.
// Restart before the 30-day certificate expires. No public CA or DNS is required.
func Certificate(key ed25519.PrivateKey) (tls.Certificate, error) {
	if len(key) != ed25519.PrivateKeySize {
		return tls.Certificate{}, errors.New("invalid identity key")
	}
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return tls.Certificate{}, err
	}
	serial.Add(serial, big.NewInt(1))
	pub := key.Public().(ed25519.PublicKey)
	now := time.Now()
	tmpl := &x509.Certificate{SerialNumber: serial, Subject: pkix.Name{CommonName: ID(pub)}, NotBefore: now.Add(-time.Minute), NotAfter: now.Add(30 * 24 * time.Hour), KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth, x509.ExtKeyUsageClientAuth}, BasicConstraintsValid: true}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, pub, key)
	if err != nil {
		return tls.Certificate{}, err
	}
	return tls.Certificate{Certificate: [][]byte{der}, PrivateKey: key}, nil
}

// PeerID validates the self-signed leaf and returns its key fingerprint.
// TLS verifies possession of the private key in CertificateVerify.
func PeerID(state tls.ConnectionState, usage x509.ExtKeyUsage) (string, error) {
	if len(state.PeerCertificates) != 1 {
		return "", errors.New("exactly one peer leaf certificate required")
	}
	c := state.PeerCertificates[0]
	pub, ok := c.PublicKey.(ed25519.PublicKey)
	if !ok || len(pub) != ed25519.PublicKeySize || c.IsCA || c.KeyUsage&x509.KeyUsageDigitalSignature == 0 {
		return "", errors.New("invalid peer certificate key or usage")
	}
	now := time.Now()
	if now.Before(c.NotBefore) || !now.Before(c.NotAfter) {
		return "", errors.New("expired or not yet valid peer certificate")
	}
	allowed := false
	for _, u := range c.ExtKeyUsage {
		if u == usage {
			allowed = true
		}
	}
	if !allowed {
		return "", errors.New("invalid peer certificate purpose")
	}
	if err := c.CheckSignature(c.SignatureAlgorithm, c.RawTBSCertificate, c.Signature); err != nil {
		return "", errors.New("peer leaf is not self-signed by its key")
	}
	return ID(pub), nil
}

func ServerConfig(cert tls.Certificate, store Store) *tls.Config {
	return &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}, ClientAuth: tls.RequireAnyClientCert, SessionTicketsDisabled: true, VerifyConnection: func(s tls.ConnectionState) error {
		id, err := PeerID(s, x509.ExtKeyUsageClientAuth)
		if err != nil {
			return err
		}
		if !store.Allowed(id) {
			return errors.New("peer not authorized for Echo")
		}
		return nil
	}}
}

// ClientConfig uses explicit public-key pinning IN PLACE OF CA/hostname validation.
// InsecureSkipVerify is only used together with the mandatory verifier below.
func ClientConfig(cert tls.Certificate, store Store, expected string) (*tls.Config, error) {
	if !store.Allowed(expected) {
		return nil, errors.New("target fingerprint has no local Echo permission")
	}
	return &tls.Config{MinVersion: tls.VersionTLS13, Certificates: []tls.Certificate{cert}, InsecureSkipVerify: true, SessionTicketsDisabled: true, VerifyConnection: func(s tls.ConnectionState) error {
		id, err := PeerID(s, x509.ExtKeyUsageServerAuth)
		if err != nil {
			return err
		}
		if id != expected || !store.Allowed(id) {
			return errors.New("server fingerprint mismatch or revoked")
		}
		return nil
	}}, nil
}

// Authorize checks live local policy even for an already established connection.
func Authorize(store Store, next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil || !r.TLS.HandshakeComplete {
			http.Error(w, "mutual TLS required", http.StatusForbidden)
			return
		}
		id, err := PeerID(*r.TLS, x509.ExtKeyUsageClientAuth)
		if err != nil || !store.Allowed(id) {
			http.Error(w, "peer not authorized", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// Address deliberately limits preview LAN endpoints to explicit IPv4 RFC1918 or loopback.
func Address(addr string, allowZero bool) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	ip := net.ParseIP(host)
	n, err := strconv.Atoi(port)
	if err != nil || n < 0 || n > 65535 || (!allowZero && n == 0) || ip == nil || ip.To4() == nil || (!ip.IsPrivate() && !ip.IsLoopback()) || ip.String() != host {
		return errors.New("explicit private or loopback IPv4 address and port required")
	}
	return nil
}
func URL(raw string) (*url.URL, error) {
	u, err := url.Parse(raw)
	if err != nil || u.Scheme != "https" || u.User != nil || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
		return nil, errors.New("explicit HTTPS URL required")
	}
	if err = Address(u.Host, false); err != nil {
		return nil, err
	}
	return u, nil
}
