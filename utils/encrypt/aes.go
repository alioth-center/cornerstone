package encrypt

import (
	"crypto/aes"
	"crypto/cipher"
	"errors"
)

var (
	ErrInvalidKeySize    = errors.New("invalid key size")
	ErrInvalidIVSize     = errors.New("iv length must be 16 bytes")
	ErrInvalidCipherSize = errors.New("ciphertext length must be multiple of block size")
	ErrInvalidPadding    = errors.New("invalid padding")
	ErrEmptyCiphertext   = errors.New("empty ciphertext")
)

// AesCbcEncrypt encrypts plaintext using AES-CBC mode with PKCS7 padding.
func AesCbcEncrypt(key, iv, plainText []byte) (result []byte, err error) {
	if len(iv) != aes.BlockSize {
		return nil, ErrInvalidIVSize
	}

	block, cipherErr := aes.NewCipher(key)
	if cipherErr != nil {
		return nil, cipherErr
	}

	// PKCS7 padding
	padding := aes.BlockSize - len(plainText)%aes.BlockSize
	paddedText := make([]byte, len(plainText)+padding)
	copy(paddedText, plainText)
	for i := len(plainText); i < len(paddedText); i++ {
		paddedText[i] = byte(padding)
	}

	result = make([]byte, len(paddedText))
	mode := cipher.NewCBCEncrypter(block, iv)
	mode.CryptBlocks(result, paddedText)

	return result, nil
}

// AesCbcDecrypt decrypts ciphertext using AES-CBC mode and removes PKCS7 padding.
func AesCbcDecrypt(key, iv, cipherText []byte) (result []byte, err error) {
	if len(iv) != aes.BlockSize {
		return nil, ErrInvalidIVSize
	}

	if len(cipherText) == 0 {
		return nil, ErrEmptyCiphertext
	}

	block, cipherErr := aes.NewCipher(key)
	if cipherErr != nil {
		return nil, cipherErr
	}

	if len(cipherText)%aes.BlockSize != 0 {
		return nil, ErrInvalidCipherSize
	}

	result = make([]byte, len(cipherText))
	mode := cipher.NewCBCDecrypter(block, iv)
	mode.CryptBlocks(result, cipherText)

	// Validate and remove PKCS7 padding
	padding := int(result[len(result)-1])
	if padding == 0 || padding > aes.BlockSize || padding > len(result) {
		return nil, ErrInvalidPadding
	}

	// Verify padding bytes
	for i := len(result) - padding; i < len(result); i++ {
		if result[i] != byte(padding) {
			return nil, ErrInvalidPadding
		}
	}

	result = result[:len(result)-padding]

	return result, nil
}

// AesGcmEncrypt encrypts plaintext using AES-GCM mode (recommended for most use cases).
// GCM provides both confidentiality and authenticity.
func AesGcmEncrypt(key, nonce, plainText, additionalData []byte) (ciphertext, tag []byte, err error) {
	if len(nonce) != 12 {
		return nil, nil, errors.New("nonce length must be 12 bytes for GCM")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, nil, err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, nil, err
	}

	sealed := aesgcm.Seal(nil, nonce, plainText, additionalData)
	tagSize := aesgcm.Overhead()

	return sealed[:len(sealed)-tagSize], sealed[len(sealed)-tagSize:], nil
}

// AesGcmDecrypt decrypts ciphertext using AES-GCM mode.
func AesGcmDecrypt(key, nonce, ciphertext, tag, additionalData []byte) (plainText []byte, err error) {
	if len(nonce) != 12 {
		return nil, errors.New("nonce length must be 12 bytes for GCM")
	}

	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}

	aesgcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}

	// Combine ciphertext and tag for Open
	sealed := make([]byte, len(ciphertext)+len(tag))
	copy(sealed, ciphertext)
	copy(sealed[len(ciphertext):], tag)

	plainText, err = aesgcm.Open(nil, nonce, sealed, additionalData)
	if err != nil {
		return nil, err
	}

	return plainText, nil
}
