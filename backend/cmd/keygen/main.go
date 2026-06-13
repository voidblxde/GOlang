package main

import (
	"fmt"
	"os"

	"stepabank/internal/crypto"
)

func main() {
	pub, priv, err := crypto.GeneratePGPKeyPair("StepaBank", "cards", "cards@stepabank.local")
	if err != nil {
		fmt.Fprintf(os.Stderr, "generate keys: %v\n", err)
		os.Exit(1)
	}

	if err := os.WriteFile("pgp_public.asc", []byte(pub), 0600); err != nil {
		fmt.Fprintf(os.Stderr, "write public key: %v\n", err)
		os.Exit(1)
	}
	if err := os.WriteFile("pgp_private.asc", []byte(priv), 0600); err != nil {
		fmt.Fprintf(os.Stderr, "write private key: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("pgp_public.asc, pgp_private.asc")
	fmt.Println("PGP_PUBLIC_KEY, PGP_PRIVATE_KEY: содержимое файлов")
}
