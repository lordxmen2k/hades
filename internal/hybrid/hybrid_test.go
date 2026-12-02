package hybrid

import (
	"bytes"
	"errors"
	"testing"
)

func TestRoundTrip(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	server, err := NewServer()
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}

	ct, serverPub, serverSS, err := server.Encapsulate(client.EncapsulationKey(), client.X25519PublicKey())
	if err != nil {
		t.Fatalf("Encapsulate: %v", err)
	}
	clientSS, err := client.Decapsulate(ct, serverPub)
	if err != nil {
		t.Fatalf("Decapsulate: %v", err)
	}
	if !bytes.Equal(serverSS, clientSS) {
		t.Fatalf("shared secrets differ: server %x, client %x", serverSS, clientSS)
	}
	if len(clientSS) != SharedSecretSize {
		t.Fatalf("shared secret is %d bytes, want %d", len(clientSS), SharedSecretSize)
	}
}

func TestSizesMatchFIPS203(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	if got := len(client.EncapsulationKey()); got != MLKEM768EncapsulationKeySize {
		t.Fatalf("encapsulation key is %d bytes, want %d", got, MLKEM768EncapsulationKeySize)
	}
	if got := len(client.X25519PublicKey()); got != X25519KeySize {
		t.Fatalf("X25519 public key is %d bytes, want %d", got, X25519KeySize)
	}

	server, err := NewServer()
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ct, _, _, err := server.Encapsulate(client.EncapsulationKey(), client.X25519PublicKey())
	if err != nil {
		t.Fatalf("Encapsulate: %v", err)
	}
	if got := len(ct); got != MLKEM768CiphertextSize {
		t.Fatalf("ciphertext is %d bytes, want %d", got, MLKEM768CiphertextSize)
	}
}

// ML-KEM uses implicit rejection (FIPS 203): a tampered ciphertext does not
// raise an error, it produces a different shared secret. The mismatch is what
// the caller detects, so that is what this test asserts.
func TestTamperedCiphertextYieldsDifferentSecret(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	server, err := NewServer()
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ct, serverPub, serverSS, err := server.Encapsulate(client.EncapsulationKey(), client.X25519PublicKey())
	if err != nil {
		t.Fatalf("Encapsulate: %v", err)
	}
	ct[0] ^= 0xff
	clientSS, err := client.Decapsulate(ct, serverPub)
	if err != nil {
		t.Fatalf("Decapsulate: %v", err)
	}
	if bytes.Equal(serverSS, clientSS) {
		t.Fatal("a tampered ciphertext must not produce the same shared secret")
	}
}

func TestWrongClientKeyYieldsDifferentSecret(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	other, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	server, err := NewServer()
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ct, serverPub, serverSS, err := server.Encapsulate(other.EncapsulationKey(), other.X25519PublicKey())
	if err != nil {
		t.Fatalf("Encapsulate: %v", err)
	}
	clientSS, err := client.Decapsulate(ct, serverPub)
	if err != nil {
		t.Fatalf("Decapsulate: %v", err)
	}
	if bytes.Equal(serverSS, clientSS) {
		t.Fatal("a ciphertext for another client must not produce the same shared secret")
	}
}

func TestWrongCiphertextLengthIsRejected(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	server, err := NewServer()
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	ct, serverPub, _, err := server.Encapsulate(client.EncapsulationKey(), client.X25519PublicKey())
	if err != nil {
		t.Fatalf("Encapsulate: %v", err)
	}
	if _, err := client.Decapsulate(ct[:len(ct)-1], serverPub); !errors.Is(err, ErrDecapsulation) {
		t.Fatalf("got error %v, want ErrDecapsulation", err)
	}
}

func TestMalformedPublicKeyRejected(t *testing.T) {
	client, err := NewClient()
	if err != nil {
		t.Fatalf("NewClient: %v", err)
	}
	server, err := NewServer()
	if err != nil {
		t.Fatalf("NewServer: %v", err)
	}
	if _, _, _, err := server.Encapsulate(client.EncapsulationKey(), []byte("not a key")); !errors.Is(err, ErrInvalidPublicKey) {
		t.Fatalf("got error %v, want ErrInvalidPublicKey", err)
	}
}
