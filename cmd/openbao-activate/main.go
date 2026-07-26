// openbao-activate admits one locally supplied signed plugin release.
package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/Nathan-E-White/openbao-codex-plugin/internal/activation"
)

func main() {
	var request activation.Request
	flag.StringVar(&request.Archive, "archive", "", "path to a versioned release archive")
	flag.StringVar(&request.DetachedHash, "checksum", "", "path to the detached archive SHA-256")
	flag.StringVar(&request.ManifestProof, "signature", "", "path to the detached manifest signature")
	flag.StringVar(&request.TrustFile, "trust", "", "path to the separately pinned Ed25519 public key")
	flag.StringVar(&request.Root, "root", "", "local release root")
	flag.Parse()
	if flag.NArg() != 0 {
		fmt.Fprintln(os.Stderr, "openbao-activate: positional arguments are not supported")
		os.Exit(2)
	}
	if _, err := activation.Activate(request); err != nil {
		fmt.Fprintln(os.Stderr, "openbao-activate:", err)
		os.Exit(1)
	}
}
