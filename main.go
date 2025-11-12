package main

import (
	"fmt"
	"os"

	"github.com/deatil/go-cryptobin/cryptobin/crypto"
)

var (
	key = []byte("nhbiotasihdughicopasxjlbcnvwaeuh")
	iv  = []byte("kiadsjfgpomcjknorjgujksoifhjoasf")
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("LUMINES REMASTERED assets decryptor")
		fmt.Println("")
		fmt.Printf("Usage:\n\t%s <file>.bytes\n", os.Args[0])
		fmt.Println("")
		fmt.Println("You can get .bytes files by using https://github.com/AssetRipper/AssetRipper and exporting data as Unity project.")
		os.Exit(1)
	}

	data, err := os.ReadFile(os.Args[1])
	if err != nil {
		panic(err)
	}

	cb := crypto.
		FromBytes(data).
		WithKey(key).
		WithIv(iv).
		Rijndael256().
		CBC()
	cb = cb.Decrypt()

	if cb.Error() != nil {
		panic(cb.Error())
	}

	outfile := os.Args[1] + "_decrypted"
	if err = os.WriteFile(outfile, cb.ToBytes(), 0644); err != nil {
		panic(err)
	}

	fmt.Printf("Decrypted to %s\n", outfile)
}
