package ym

import (
	"bytes"
	"encoding/hex"
	"testing"
)

func TestDecryptAESCTRVector(t *testing.T) {
	key := "000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f"
	plaintext, err := hex.DecodeString("000102030405060708090a0b0c0d0e0f101112131415161718191a1b1c1d1e1f202122232425262728292a2b2c2d2e2f303132333435363738393a3b3c3d3e3f")
	if err != nil {
		t.Fatal(err)
	}
	ciphertext, err := hex.DecodeString("f29102b52e4c99d7a1fa9061d123798fe04c64bd5eac89f2beef812a54df28222e9d97fd9109a59a2081831e3401bfb6e27264601cb45618b8a789b8f9c26369")
	if err != nil {
		t.Fatal(err)
	}
	decrypted, err := Decrypt(ciphertext, key)
	if err != nil {
		t.Fatal(err)
	}
	if !bytes.Equal(decrypted, plaintext) {
		t.Fatalf("decrypted data mismatch:\n got %x\nwant %x", decrypted, plaintext)
	}
}

func TestDecryptRejectsInvalidKey(t *testing.T) {
	if _, err := Decrypt([]byte("data"), "not-hex"); err == nil {
		t.Fatal("expected an error for an invalid hex key")
	}
	if _, err := Decrypt([]byte("data"), "0011"); err == nil {
		t.Fatal("expected an error for an invalid AES key size")
	}
}
