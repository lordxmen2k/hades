package identity

import (
	"bytes"
	"errors"
	"testing"
	"time"
)

func TestSignAndVerify(t *testing.T) {
	pub, sk, err := GenerateKey(time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	doc := []byte("the secret lives in the ninth circle")

	sig, err := Sign(sk, doc)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if err := Verify(pub, doc, sig); err != nil {
		t.Fatalf("Verify: %v", err)
	}
}

func TestVerifyRejectsTamperedDocument(t *testing.T) {
	pub, sk, err := GenerateKey(time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	doc := []byte("the secret lives in the ninth circle")
	sig, err := Sign(sk, doc)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	tampered := append([]byte(nil), doc...)
	tampered[0] ^= 0xff
	if err := Verify(pub, tampered, sig); err == nil {
		t.Fatal("expected verification to fail")
	}
}

func TestVerifyRejectsWrongKey(t *testing.T) {
	pub, _, err := GenerateKey(time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	_, otherSK, err := GenerateKey(time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	doc := []byte("document")
	sig, err := Sign(otherSK, doc)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	err = Verify(pub, doc, sig)
	if !errors.Is(err, ErrFingerprintMismatch) {
		t.Fatalf("got error %v, want ErrFingerprintMismatch", err)
	}
}

func TestExpiredIdentityRejected(t *testing.T) {
	pub, sk, err := GenerateKey(time.Now().Add(-2*time.Hour), time.Now().Add(-time.Hour))
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	doc := []byte("document")
	sig, err := Sign(sk, doc)
	if err != nil {
		t.Fatalf("Sign: %v", err)
	}
	if err := Verify(pub, doc, sig); !errors.Is(err, ErrExpired) {
		t.Fatalf("got error %v, want ErrExpired", err)
	}
}

func TestFingerprintIsStable(t *testing.T) {
	pub, _, err := GenerateKey(time.Now().Add(-time.Hour), time.Now().Add(time.Hour))
	if err != nil {
		t.Fatalf("GenerateKey: %v", err)
	}
	if pub.Fingerprint != Fingerprint(decodeBase64(pub.PublicKey)) {
		t.Fatal("fingerprint does not match the public key bytes")
	}
	if !bytes.HasPrefix([]byte(pub.Fingerprint), []byte(FingerprintPrefix)) {
		t.Fatalf("unexpected fingerprint format %q", pub.Fingerprint)
	}
}
