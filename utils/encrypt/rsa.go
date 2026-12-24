package encrypt

import (
	"crypto"
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"errors"
)

const (
	DefaultRSAKeyBits = 2048
)

var (
	ErrInvalidKey         = errors.New("invalid key")
	ErrInvalidCiphertext  = errors.New("invalid ciphertext")
	ErrInvalidPlaintext   = errors.New("invalid plaintext")
	ErrInvalidPEMFormat   = errors.New("invalid PEM format")
	ErrUnsupportedKeyType = errors.New("unsupported key type")
)

// GenerateRSAKeyPair generates a new RSA key pair with the specified bits.
// If bits is 0 or negative, DefaultRSAKeyBits (2048) is used.
func GenerateRSAKeyPair(bits int) (*rsa.PrivateKey, error) {
	if bits <= 0 {
		bits = DefaultRSAKeyBits
	}

	return rsa.GenerateKey(rand.Reader, bits)
}

// RSAEncrypt encrypts plaintext using RSA-OAEP with SHA-256.
// OAEP is more secure than PKCS1v15 padding.
func RSAEncrypt(publicKey *rsa.PublicKey, plaintext []byte) ([]byte, error) {
	if publicKey == nil {
		return nil, ErrInvalidKey
	}

	if len(plaintext) == 0 {
		return nil, ErrInvalidPlaintext
	}

	hash := sha256.New()
	ciphertext, err := rsa.EncryptOAEP(hash, rand.Reader, publicKey, plaintext, nil)
	if err != nil {
		return nil, err
	}

	return ciphertext, nil
}

// RSADecrypt decrypts ciphertext using RSA-OAEP with SHA-256.
func RSADecrypt(privateKey *rsa.PrivateKey, ciphertext []byte) ([]byte, error) {
	if privateKey == nil {
		return nil, ErrInvalidKey
	}

	if len(ciphertext) == 0 {
		return nil, ErrInvalidCiphertext
	}

	hash := sha256.New()
	plaintext, err := rsa.DecryptOAEP(hash, rand.Reader, privateKey, ciphertext, nil)
	if err != nil {
		return nil, err
	}

	return plaintext, nil
}

// RSASign signs data using RSA-PSS with SHA-256.
// PSS is recommended over PKCS1v15 for new applications.
func RSASign(privateKey *rsa.PrivateKey, data []byte) ([]byte, error) {
	if privateKey == nil {
		return nil, ErrInvalidKey
	}

	if len(data) == 0 {
		return nil, ErrInvalidPlaintext
	}

	hashed := sha256.Sum256(data)
	signature, err := rsa.SignPSS(rand.Reader, privateKey, crypto.SHA256, hashed[:], nil)
	if err != nil {
		return nil, err
	}

	return signature, nil
}

// RSAVerify verifies a signature using RSA-PSS with SHA-256.
func RSAVerify(publicKey *rsa.PublicKey, data, signature []byte) error {
	if publicKey == nil {
		return ErrInvalidKey
	}

	if len(signature) == 0 {
		return ErrInvalidSignature
	}

	hashed := sha256.Sum256(data)

	return rsa.VerifyPSS(publicKey, crypto.SHA256, hashed[:], signature, nil)
}
