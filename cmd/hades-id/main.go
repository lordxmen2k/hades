// Command hades-id manages the HADES quantum-safe identity channel.
//
// No certificate authority currently issues a post-quantum certificate that a
// major browser root programme trusts, so HADES issues its own: an ML-DSA-65
// key pair, a published identity document, and detached signatures over the
// documents that identity vouches for. The trust is pinned out of band, in the
// same model TUF and Sigstore use for key rotation.
//
// Example:
//
//	hades-id keygen --private hades.key.json --public hades.pub.json
//	hades-id sign --private hades.key.json --document release.bin --out release.sig.json
//	hades-id verify --public hades.pub.json --document release.bin --signature release.sig.json
package main

import (
	"encoding/base64"
	"fmt"
	"os"
	"time"

	"github.com/lordxmen2k/hades/internal/identity"
)

func usage() {
	fmt.Fprintln(os.Stderr, "hades-id manages the HADES quantum-safe identity channel.")
	fmt.Fprintln(os.Stderr, "")
	fmt.Fprintln(os.Stderr, "Usage:")
	fmt.Fprintln(os.Stderr, "  hades-id keygen     --private <file> --public <file> [--valid-for 8760h]")
	fmt.Fprintln(os.Stderr, "  hades-id sign       --private <file> --document <file> --out <file>")
	fmt.Fprintln(os.Stderr, "  hades-id verify     --public <file> --document <file> --signature <file>")
	fmt.Fprintln(os.Stderr, "  hades-id fingerprint --public <file>")
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "keygen":
		err = keygen(os.Args[2:])
	case "sign":
		err = sign(os.Args[2:])
	case "verify":
		err = verify(os.Args[2:])
	case "fingerprint":
		err = fingerprint(os.Args[2:])
	default:
		usage()
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "hades-id:", err)
		os.Exit(1)
	}
}

func keygen(args []string) error {
	fs := newFlagSet("keygen")
	private := fs.String("private", "hades.key.json", "path for the private identity")
	public := fs.String("public", "hades.pub.json", "path for the published identity")
	validFor := fs.Duration("valid-for", 365*24*time.Hour, "identity validity period")
	if err := fs.Parse(args); err != nil {
		return err
	}

	now := time.Now().UTC()
	pub, sk, err := identity.GenerateKey(now, now.Add(*validFor))
	if err != nil {
		return err
	}
	if err := identity.WriteJSON(*private, identity.PrivateIdentity{
		Version:   identity.Version,
		Algorithm: identity.Algorithm,
		Public:    pub,
		SecretKey: base64.StdEncoding.EncodeToString(sk),
	}); err != nil {
		return err
	}
	if err := identity.WriteJSON(*public, pub); err != nil {
		return err
	}
	fmt.Printf("identity %s\n", pub.Fingerprint)
	fmt.Printf("public  %s\n", *public)
	fmt.Printf("private %s (mode 0600, never publish)\n", *private)
	return nil
}

func sign(args []string) error {
	fs := newFlagSet("sign")
	private := fs.String("private", "hades.key.json", "path to the private identity")
	document := fs.String("document", "", "document to sign")
	out := fs.String("out", "", "path for the detached signature")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *document == "" || *out == "" {
		return fmt.Errorf("--document and --out are required")
	}

	var priv identity.PrivateIdentity
	if err := identity.ReadJSON(*private, &priv); err != nil {
		return err
	}
	sk, err := base64.StdEncoding.DecodeString(priv.SecretKey)
	if err != nil {
		return fmt.Errorf("decode private key: %w", err)
	}
	data, err := os.ReadFile(*document)
	if err != nil {
		return err
	}
	sig, err := identity.Sign(sk, data)
	if err != nil {
		return err
	}
	if err := identity.WriteJSON(*out, sig); err != nil {
		return err
	}
	fmt.Printf("signed %s as %s\n", *document, sig.SignerFingerprint)
	return nil
}

func verify(args []string) error {
	fs := newFlagSet("verify")
	public := fs.String("public", "hades.pub.json", "path to the published identity")
	document := fs.String("document", "", "signed document")
	signature := fs.String("signature", "", "detached signature file")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *document == "" || *signature == "" {
		return fmt.Errorf("--document and --signature are required")
	}

	var pub identity.PublicIdentity
	if err := identity.ReadJSON(*public, &pub); err != nil {
		return err
	}
	var sig identity.DetachedSignature
	if err := identity.ReadJSON(*signature, &sig); err != nil {
		return err
	}
	data, err := os.ReadFile(*document)
	if err != nil {
		return err
	}
	if err := identity.Verify(pub, data, sig); err != nil {
		return err
	}
	fmt.Printf("valid: %s signed %s\n", pub.Fingerprint, *document)
	return nil
}

func fingerprint(args []string) error {
	fs := newFlagSet("fingerprint")
	public := fs.String("public", "hades.pub.json", "path to the published identity")
	if err := fs.Parse(args); err != nil {
		return err
	}
	var pub identity.PublicIdentity
	if err := identity.ReadJSON(*public, &pub); err != nil {
		return err
	}
	fmt.Println(pub.Fingerprint)
	return nil
}
