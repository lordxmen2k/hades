// Package identity implements the HADES quantum-safe identity channel.
//
// The channel is deliberately independent of the public web PKI. As of
// September 2026 no certificate authority issues a post-quantum certificate
// that a major browser root programme trusts, so a site cannot obtain a
// post-quantum identity by asking its CA. HADES instead issues a detached
// ML-DSA-65 identity document that the operator publishes and the peer
// verifies and pins out of band, in the same trust model that TUF and
// Sigstore use for key rotation.
//
// This is the "Sovereign" letter of HADES: the private key never leaves the
// operator's control and the trust chain does not depend on a third party
// adding a root to a list.
package identity

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"time"

	"github.com/cloudflare/circl/sign/mldsa/mldsa65"
)

const (
	// Algorithm is the signature algorithm used by the identity channel.
	Algorithm = "ML-DSA-65"

	// Version is the identity document format version.
	Version = 1

	// Context is the signature context string.
	Context = "HADES identity v1"

	// FingerprintPrefix labels the key fingerprint.
	FingerprintPrefix = "sha256:"
)

var (
	// ErrInvalidSignature reports a signature that does not verify.
	ErrInvalidSignature = errors.New("identity: signature verification failed")

	// ErrFingerprintMismatch reports a signature made by a different key.
	ErrFingerprintMismatch = errors.New("identity: signer fingerprint does not match the presented key")

	// ErrNotValidYet reports a document used before its validity window.
	ErrNotValidYet = errors.New("identity: identity is not valid yet")

	// ErrExpired reports a document used after its validity window.
	ErrExpired = errors.New("identity: identity has expired")
)

// PublicIdentity is the published half of a key pair.
type PublicIdentity struct {
	Version     int    `json:"version"`
	Algorithm   string `json:"algorithm"`
	Created     string `json:"created"`
	NotBefore   string `json:"not_before"`
	NotAfter    string `json:"not_after"`
	PublicKey   string `json:"public_key"`
	Fingerprint string `json:"fingerprint"`
}

// PrivateIdentity is the operator-held half. It never leaves the operator.
type PrivateIdentity struct {
	Version   int            `json:"version"`
	Algorithm string         `json:"algorithm"`
	Public    PublicIdentity `json:"public"`
	SecretKey string         `json:"secret_key"`
}

// DetachedSignature binds a document digest to an identity key.
type DetachedSignature struct {
	Version           int    `json:"version"`
	Algorithm         string `json:"algorithm"`
	DocumentSHA256    string `json:"document_sha256"`
	Signature         string `json:"signature"`
	SignerFingerprint string `json:"signer_fingerprint"`
	SignedAt          string `json:"signed_at"`
}

// Fingerprint returns the pinned fingerprint of a raw public key.
func Fingerprint(publicKey []byte) string {
	sum := sha256.Sum256(publicKey)
	return FingerprintPrefix + hex.EncodeToString(sum[:])
}

// GenerateKey creates an ML-DSA-65 key pair with the given validity window.
func GenerateKey(notBefore, notAfter time.Time) (PublicIdentity, []byte, error) {
	pk, sk, err := mldsa65.GenerateKey(nil)
	if err != nil {
		return PublicIdentity{}, nil, fmt.Errorf("identity: generate ML-DSA-65 key: %w", err)
	}
	now := time.Now().UTC()
	pub := PublicIdentity{
		Version:     Version,
		Algorithm:   Algorithm,
		Created:     now.Format(time.RFC3339),
		NotBefore:   notBefore.UTC().Format(time.RFC3339),
		NotAfter:    notAfter.UTC().Format(time.RFC3339),
		PublicKey:   base64.StdEncoding.EncodeToString(pk.Bytes()),
		Fingerprint: Fingerprint(pk.Bytes()),
	}
	return pub, sk.Bytes(), nil
}

// Sign produces a detached signature over the SHA-256 digest of a document.
func Sign(secretKey, document []byte) (DetachedSignature, error) {
	var sk mldsa65.PrivateKey
	if err := sk.UnmarshalBinary(secretKey); err != nil {
		return DetachedSignature{}, fmt.Errorf("identity: decode private key: %w", err)
	}
	pk, ok := sk.Public().(*mldsa65.PublicKey)
	if !ok {
		return DetachedSignature{}, errors.New("identity: private key has no ML-DSA public key")
	}
	digest := sha256.Sum256(document)
	sig := make([]byte, mldsa65.SignatureSize)
	if err := mldsa65.SignTo(&sk, digest[:], []byte(Context), true, sig); err != nil {
		return DetachedSignature{}, fmt.Errorf("identity: sign: %w", err)
	}
	return DetachedSignature{
		Version:           Version,
		Algorithm:         Algorithm,
		DocumentSHA256:    hex.EncodeToString(digest[:]),
		Signature:         base64.StdEncoding.EncodeToString(sig),
		SignerFingerprint: Fingerprint(pk.Bytes()),
		SignedAt:          time.Now().UTC().Format(time.RFC3339),
	}, nil
}

// Verify checks a detached signature against a document and a public identity.
func Verify(pub PublicIdentity, document []byte, sig DetachedSignature) error {
	if pub.Algorithm != Algorithm || sig.Algorithm != Algorithm {
		return fmt.Errorf("identity: unsupported algorithm %q/%q", pub.Algorithm, sig.Algorithm)
	}
	if pub.Fingerprint != Fingerprint(decodeBase64(pub.PublicKey)) {
		return fmt.Errorf("%w: public key does not match its own fingerprint", ErrFingerprintMismatch)
	}
	if sig.SignerFingerprint != pub.Fingerprint {
		return fmt.Errorf("%w: %s != %s", ErrFingerprintMismatch, sig.SignerFingerprint, pub.Fingerprint)
	}
	if err := checkWindow(pub); err != nil {
		return err
	}
	digest := sha256.Sum256(document)
	if hex.EncodeToString(digest[:]) != sig.DocumentSHA256 {
		return fmt.Errorf("%w: document digest mismatch", ErrInvalidSignature)
	}
	var pk mldsa65.PublicKey
	if err := pk.UnmarshalBinary(decodeBase64(pub.PublicKey)); err != nil {
		return fmt.Errorf("identity: decode public key: %w", err)
	}
	if !mldsa65.Verify(&pk, digest[:], []byte(Context), decodeBase64(sig.Signature)) {
		return ErrInvalidSignature
	}
	return nil
}

func checkWindow(pub PublicIdentity) error {
	now := time.Now().UTC()
	if t, err := time.Parse(time.RFC3339, pub.NotBefore); err == nil && now.Before(t) {
		return ErrNotValidYet
	}
	if t, err := time.Parse(time.RFC3339, pub.NotAfter); err == nil && now.After(t) {
		return ErrExpired
	}
	return nil
}

func decodeBase64(s string) []byte {
	b, err := base64.StdEncoding.DecodeString(s)
	if err != nil {
		return nil
	}
	return b
}

// WriteJSON writes an indented JSON document with restrictive permissions.
func WriteJSON(path string, v any) error {
	data, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return fmt.Errorf("identity: encode JSON: %w", err)
	}
	data = append(data, '\n')
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return fmt.Errorf("identity: write %s: %w", path, err)
	}
	return nil
}

// ReadJSON reads a JSON document.
func ReadJSON(path string, v any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("identity: read %s: %w", path, err)
	}
	if err := json.Unmarshal(data, v); err != nil {
		return fmt.Errorf("identity: decode %s: %w", path, err)
	}
	return nil
}
