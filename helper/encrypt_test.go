package helper

import "testing"

func TestEncryptDecryptRoundTrip(t *testing.T) {
	encryptionSecretKey = []byte("0123456789abcdef0123456789abcdef")
	encrypted, err := Encrypt("123456")
	if err != nil {
		t.Fatal(err)
	}
	if encrypted == "123456" {
		t.Fatal("the code is stored as typed")
	}
	again, err := Encrypt("123456")
	if err != nil {
		t.Fatal(err)
	}
	if again == encrypted {
		t.Fatal("encrypting the same code twice gives the same text")
	}
	decrypted, err := Decrypt(encrypted)
	if err != nil {
		t.Fatal(err)
	}
	if decrypted != "123456" {
		t.Fatalf("decrypted %q, want 123456", decrypted)
	}
}
