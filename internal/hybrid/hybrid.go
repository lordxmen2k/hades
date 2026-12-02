// Package hybrid implements the HADES hybrid key encapsulation construction.
//
// The construction combines X25519 (classical, RFC 7748) with ML-KEM-768
// (post-quantum, NIST FIPS 203) so the derived shared secret survives the
// failure of either component. The shared secret is HKDF-SHA256 over the
// concatenation of the two component secrets, matching the ordering used by
// the TLS 1.3 X25519MLKEM768 group (RFC 10024).
//
// This is a library-level construction with its own KDF label. It is not
// wire-compatible with the TLS 1.3 group; Go's crypto/tls implements that
// group directly and HADES uses it for transport.
//
// ML-KEM follows the implicit rejection rule of FIPS 203: a ciphertext that
// fails its integrity check produces a different shared secret rather than an
// error. A tampered or substituted ciphertext is therefore detected by the
// caller comparing the two shared secrets, exactly as TLS detects a modified
// handshake by comparing the Finished message. Decapsulate reports an error
// only when the ciphertext length is wrong.
package hybrid

import (
	"crypto/ecdh"
	"crypto/hkdf"
	"crypto/mlkem"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
)

const (
	// SharedSecretSize is the length in bytes of the derived shared secret.
	SharedSecretSize = 32

	// MLKEM768EncapsulationKeySize is the size of an ML-KEM-768 encapsulation key.
	MLKEM768EncapsulationKeySize = 1184

	// MLKEM768CiphertextSize is the size of an ML-KEM-768 ciphertext.
	MLKEM768CiphertextSize = 1088

	// MLKEM768SharedSecretSize is the size of the ML-KEM-768 shared secret.
	MLKEM768SharedSecretSize = 32

	// X25519KeySize is the size of an X25519 public key or shared secret.
	X25519KeySize = 32
)

// KDFInfo is the HKDF-Expand info label used by the construction.
const KDFInfo = "HADES hybrid KEM X25519+ML-KEM-768 v1"

var (
	// ErrDecapsulation reports an ML-KEM ciphertext that cannot be
	// decapsulated at all, for example because its length is wrong.
	ErrDecapsulation = errors.New("hybrid: ML-KEM ciphertext rejected")

	// ErrInvalidPublicKey reports a malformed peer public key.
	ErrInvalidPublicKey = errors.New("hybrid: invalid peer public key")
)

// Client holds the client's long-lived key material.
type Client struct {
	mlkem *mlkem.DecapsulationKey768
	ecdh  *ecdh.PrivateKey
}

// Server holds the server's per-handshake key material.
type Server struct {
	ecdh *ecdh.PrivateKey
}

// NewClient generates an ML-KEM-768 key pair and an X25519 key pair.
func NewClient() (*Client, error) {
	dk, err := mlkem.GenerateKey768()
	if err != nil {
		return nil, fmt.Errorf("hybrid: generate ML-KEM-768 key: %w", err)
	}
	sk, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("hybrid: generate X25519 key: %w", err)
	}
	return &Client{mlkem: dk, ecdh: sk}, nil
}

// EncapsulationKey returns a copy of the client's ML-KEM-768 encapsulation key.
func (c *Client) EncapsulationKey() []byte {
	return c.mlkem.EncapsulationKey().Bytes()
}

// X25519PublicKey returns a copy of the client's X25519 public key.
func (c *Client) X25519PublicKey() []byte {
	return c.ecdh.PublicKey().Bytes()
}

// Decapsulate recovers the shared secret from the server's ciphertext and
// X25519 public key.
func (c *Client) Decapsulate(ciphertext, serverX25519 []byte) ([]byte, error) {
	if len(ciphertext) != MLKEM768CiphertextSize {
		return nil, fmt.Errorf("%w: ciphertext is %d bytes, want %d", ErrDecapsulation, len(ciphertext), MLKEM768CiphertextSize)
	}
	peer, err := ecdh.X25519().NewPublicKey(serverX25519)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrInvalidPublicKey, err)
	}
	x25519SS, err := c.ecdh.ECDH(peer)
	if err != nil {
		return nil, fmt.Errorf("hybrid: X25519 shared secret: %w", err)
	}
	pqSS, err := c.mlkem.Decapsulate(ciphertext)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrDecapsulation, err)
	}
	return derive(pqSS, x25519SS)
}

// NewServer generates an ephemeral X25519 key pair for one handshake.
func NewServer() (*Server, error) {
	sk, err := ecdh.X25519().GenerateKey(rand.Reader)
	if err != nil {
		return nil, fmt.Errorf("hybrid: generate X25519 key: %w", err)
	}
	return &Server{ecdh: sk}, nil
}

// Encapsulate produces the ciphertext, the server's X25519 public key and the
// shared secret for the given client public material.
func (s *Server) Encapsulate(clientEncapsulationKey, clientX25519 []byte) (ciphertext, serverX25519, sharedSecret []byte, err error) {
	ek, err := mlkem.NewEncapsulationKey768(clientEncapsulationKey)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("%w: %v", ErrInvalidPublicKey, err)
	}
	peer, err := ecdh.X25519().NewPublicKey(clientX25519)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("%w: %v", ErrInvalidPublicKey, err)
	}
	pqSS, ct := ek.Encapsulate()
	x25519SS, err := s.ecdh.ECDH(peer)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("hybrid: X25519 shared secret: %w", err)
	}
	ss, err := derive(pqSS, x25519SS)
	if err != nil {
		return nil, nil, nil, err
	}
	return ct, s.ecdh.PublicKey().Bytes(), ss, nil
}

// derive runs HKDF-SHA256 over the two component secrets. The post-quantum
// secret comes first, matching RFC 10024 for the X25519MLKEM768 group.
func derive(pqSS, x25519SS []byte) ([]byte, error) {
	ikm := make([]byte, 0, len(pqSS)+len(x25519SS))
	ikm = append(ikm, pqSS...)
	ikm = append(ikm, x25519SS...)

	prk, err := hkdf.Extract(sha256.New, ikm, nil)
	if err != nil {
		return nil, fmt.Errorf("hybrid: HKDF extract: %w", err)
	}
	ss, err := hkdf.Expand(sha256.New, prk, KDFInfo, SharedSecretSize)
	if err != nil {
		return nil, fmt.Errorf("hybrid: HKDF expand: %w", err)
	}
	return ss, nil
}
