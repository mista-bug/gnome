package helpers

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"io"
	"log"

	"golang.org/x/crypto/argon2"
)

func Encrypt(password string, imageData []byte) []byte {
	salt := generateSalt()
	key := deriveKey(password, salt)
	cipherBlock := generateCipherBlock(key)
	gcmBlock := generateGCM(cipherBlock)
	nonce := generateNonce(gcmBlock)
	ciphertext := gcmBlock.Seal(nil,nonce,imageData,nil)
	result := append(salt,nonce...)
	result = append(result, ciphertext...)
	return result
}

func Decrypt(password string, ciphertext []byte) []byte {
    salt := ciphertext[:16]
    nonce := ciphertext[16:28]
    ciphertext = ciphertext[28:]
	key := deriveKey(password, salt)
	cipherBlock := generateCipherBlock(key)
	gcm := generateGCM(cipherBlock)
	plaintext, err:= gcm.Open(nil,nonce,ciphertext,nil)
	if err != nil {
        log.Fatalf("decryption failed:%s", err)
    }

	return plaintext
}

func generateSalt() []byte {
	salt := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, salt); err != nil {
		return nil
	}
	return salt
}

func generateNonce(gcm cipher.AEAD) []byte {
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		log.Fatalln("generateNonce error")
	}
	return nonce
}

func deriveKey(password string, salt []byte) []byte {
	return argon2.IDKey([]byte(password), salt, 1, 64*1024, 4, 32)
}

func generateCipherBlock(key []byte) cipher.Block {
	block, err := aes.NewCipher([]byte(key))
	if err != nil {
		log.Fatalln("generateCipherBlock error")
	}
	return block
}

func generateGCM(block cipher.Block) cipher.AEAD {
	gcmBlock, err := cipher.NewGCM(block)
	if err != nil {
		log.Fatalln("generateGCM error")
	}
	return gcmBlock
}
