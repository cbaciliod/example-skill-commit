package main

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
)

// Encrypt cifra plaintext con AES-GCM usando la clave dada.
// La clave debe tener 16, 24 o 32 bytes (AES-128/192/256).
// Devuelve el texto cifrado en hexadecimal (nonce + ciphertext).
func Encrypt(key []byte, plaintext string) (string, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return "", err
	}
	ciphertext := gcm.Seal(nonce, nonce, []byte(plaintext), nil)
	return hex.EncodeToString(ciphertext), nil
}

// Decrypt descifra un texto cifrado en hex (producido por Encrypt) usando la misma clave.
func Decrypt(key []byte, ciphertextHex string) (string, error) {
	data, err := hex.DecodeString(ciphertextHex)
	if err != nil {
		return "", err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return "", err
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return "", err
	}
	nonceSize := gcm.NonceSize()
	if len(data) < nonceSize {
		return "", errors.New("ciphertext demasiado corto")
	}
	nonce, ciphertext := data[:nonceSize], data[nonceSize:]
	plaintext, err := gcm.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return "", err
	}
	return string(plaintext), nil
}

func main() {
	key := []byte("clave-de-32-bytes-para-aes256!!!") // 32 bytes → AES-256

	mensaje := "Hola, mundo secreto!"
	fmt.Println("Original: ", mensaje)

	cifrado, err := Encrypt(key, mensaje)
	if err != nil {
		fmt.Println("Error al cifrar:", err)
		return
	}
	fmt.Println("Cifrado:  ", cifrado)

	descifrado, err := Decrypt(key, cifrado)
	if err != nil {
		fmt.Println("Error al descifrar:", err)
		return
	}
	fmt.Println("Descifrado:", descifrado)
}