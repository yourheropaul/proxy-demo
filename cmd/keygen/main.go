package main

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"log"
)

func main() {
	privateKey, err := ecdsa.GenerateKey(elliptic.P384(), rand.Reader)
	assert(err)

	derKey, err := x509.MarshalECPrivateKey(privateKey)
	assert(err)

	keyBlock := &pem.Block{
		Type:  "EC PRIVATE KEY",
		Bytes: derKey,
	}

	pem := pem.EncodeToMemory(keyBlock)
	fmt.Println(string(pem))
}

func assert(err error) {
	if err == nil {
		return
	}
	log.Fatal(err.Error())
}
