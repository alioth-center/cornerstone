package encrypt_test

import (
	"bytes"
	"crypto/aes"
	"crypto/rand"
	"crypto/rsa"
	"errors"
	"testing"

	"github.com/alioth-center/cornerstone/utils/encrypt"
)

// =============================================================================
// Test Helpers
// =============================================================================

// generateKey fills a byte slice with sequential values for testing.
func generateKey(size int) []byte {
	key := make([]byte, size)
	for i := range key {
		key[i] = byte(i)
	}
	return key
}

// generateIV creates an IV with sequential values for testing.
func generateIV() []byte {
	iv := make([]byte, aes.BlockSize)
	for i := range iv {
		iv[i] = byte(i)
	}
	return iv
}

// generateNonce creates a 12-byte nonce with sequential values for testing.
func generateNonce() []byte {
	nonce := make([]byte, 12)
	for i := range nonce {
		nonce[i] = byte(i)
	}
	return nonce
}

// =============================================================================
// AES-CBC Tests
// =============================================================================

func TestAesCbcEncrypt(t *testing.T) {
	t.Run("encrypt successfully", func(t *testing.T) {
		key := generateKey(32) // AES-256
		iv := generateIV()
		plainText := []byte("hello world")

		cipherText, err := encrypt.AesCbcEncrypt(key, iv, plainText)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(cipherText) == 0 {
			t.Error("expected non-empty cipher text")
		}
		if len(cipherText)%aes.BlockSize != 0 {
			t.Errorf("cipher text length should be multiple of block size, got: %d", len(cipherText))
		}
	})

	t.Run("encrypt empty plaintext", func(t *testing.T) {
		key := generateKey(32)
		iv := generateIV()
		plainText := make([]byte, 0)

		cipherText, err := encrypt.AesCbcEncrypt(key, iv, plainText)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		// Empty plaintext should still produce a block of cipher text due to padding
		if len(cipherText) != aes.BlockSize {
			t.Errorf("expected cipher text length %d, got: %d", aes.BlockSize, len(cipherText))
		}
	})

	t.Run("encrypt with invalid key size", func(t *testing.T) {
		key := make([]byte, 15) // Invalid key size
		iv := generateIV()
		plainText := []byte("hello world")

		_, err := encrypt.AesCbcEncrypt(key, iv, plainText)
		if err == nil {
			t.Error("expected error for invalid key size")
		}
	})

	t.Run("encrypt with invalid IV size", func(t *testing.T) {
		key := generateKey(32)
		iv := make([]byte, 10) // Invalid IV size
		plainText := []byte("hello world")

		_, err := encrypt.AesCbcEncrypt(key, iv, plainText)
		if !errors.Is(err, encrypt.ErrInvalidIVSize) {
			t.Errorf("expected ErrInvalidIVSize, got: %v", err)
		}
	})

	t.Run("encrypt with different AES key sizes", func(t *testing.T) {
		keySizes := []struct {
			name string
			size int
		}{
			{"AES-128", 16},
			{"AES-192", 24},
		}

		for _, tc := range keySizes {
			t.Run(tc.name, func(t *testing.T) {
				key := generateKey(tc.size)
				iv := generateIV()
				plainText := []byte("hello world")

				cipherText, err := encrypt.AesCbcEncrypt(key, iv, plainText)
				if err != nil {
					t.Fatalf("unexpected error: %v", err)
				}
				if len(cipherText) == 0 {
					t.Error("expected non-empty cipher text")
				}
			})
		}
	})

	t.Run("encrypt long plaintext", func(t *testing.T) {
		key := generateKey(32)
		iv := generateIV()
		plainText := make([]byte, 1000)

		cipherText, err := encrypt.AesCbcEncrypt(key, iv, plainText)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(cipherText) <= len(plainText) {
			t.Error("cipher text should be longer due to padding")
		}
	})
}

func TestAesCbcDecrypt(t *testing.T) {
	t.Run("encrypt and decrypt successfully", func(t *testing.T) {
		key := generateKey(32)
		iv := generateIV()
		plainText := []byte("hello world, this is a test message!")

		cipherText, err := encrypt.AesCbcEncrypt(key, iv, plainText)
		if err != nil {
			t.Fatalf("encrypt error: %v", err)
		}

		decrypted, err := encrypt.AesCbcDecrypt(key, iv, cipherText)
		if err != nil {
			t.Fatalf("decrypt error: %v", err)
		}

		if !bytes.Equal(plainText, decrypted) {
			t.Errorf("decrypted text mismatch: expected %s, got %s", plainText, decrypted)
		}
	})

	t.Run("decrypt with invalid key size", func(t *testing.T) {
		key := make([]byte, 15) // Invalid key size
		iv := generateIV()
		cipherText := make([]byte, aes.BlockSize*2)

		_, err := encrypt.AesCbcDecrypt(key, iv, cipherText)
		if err == nil {
			t.Error("expected error for invalid key size")
		}
	})

	t.Run("decrypt with invalid IV size", func(t *testing.T) {
		key := generateKey(32)
		iv := make([]byte, 10) // Invalid IV size
		cipherText := make([]byte, aes.BlockSize*2)

		_, err := encrypt.AesCbcDecrypt(key, iv, cipherText)
		if !errors.Is(err, encrypt.ErrInvalidIVSize) {
			t.Errorf("expected ErrInvalidIVSize, got: %v", err)
		}
	})

	t.Run("decrypt with invalid cipher text length", func(t *testing.T) {
		key := generateKey(32)
		iv := generateIV()
		cipherText := make([]byte, 15) // Not a multiple of block size

		_, err := encrypt.AesCbcDecrypt(key, iv, cipherText)
		if !errors.Is(err, encrypt.ErrInvalidCipherSize) {
			t.Errorf("expected ErrInvalidCipherSize, got: %v", err)
		}
	})

	t.Run("decrypt empty ciphertext", func(t *testing.T) {
		key := generateKey(32)
		iv := generateIV()

		_, err := encrypt.AesCbcDecrypt(key, iv, make([]byte, 0))
		if !errors.Is(err, encrypt.ErrEmptyCiphertext) {
			t.Errorf("expected ErrEmptyCiphertext, got: %v", err)
		}
	})

	t.Run("decrypt with invalid padding", func(t *testing.T) {
		key := generateKey(32)
		iv := generateIV()
		// Create a cipher text with invalid padding
		cipherText := make([]byte, aes.BlockSize*2)

		_, err := encrypt.AesCbcDecrypt(key, iv, cipherText)
		if !errors.Is(err, encrypt.ErrInvalidPadding) {
			t.Errorf("expected ErrInvalidPadding, got: %v", err)
		}
	})

	t.Run("encrypt and decrypt various plaintexts", func(t *testing.T) {
		testCases := []struct {
			name      string
			plainText []byte
		}{
			{"single block", []byte("test")},
			{"empty plaintext", make([]byte, 0)},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				key := generateKey(32)
				iv := generateIV()

				cipherText, err := encrypt.AesCbcEncrypt(key, iv, tc.plainText)
				if err != nil {
					t.Fatalf("encrypt error: %v", err)
				}

				decrypted, err := encrypt.AesCbcDecrypt(key, iv, cipherText)
				if err != nil {
					t.Fatalf("decrypt error: %v", err)
				}

				if !bytes.Equal(tc.plainText, decrypted) {
					t.Errorf("decrypted text mismatch: expected %s, got %s", tc.plainText, decrypted)
				}
			})
		}
	})

	t.Run("decrypt with wrong key", func(t *testing.T) {
		key := generateKey(32)
		wrongKey := generateKey(32)
		// Make wrongKey different
		for i := range wrongKey {
			wrongKey[i] += 100
		}
		iv := generateIV()
		plainText := []byte("hello world")

		cipherText, err := encrypt.AesCbcEncrypt(key, iv, plainText)
		if err != nil {
			t.Fatalf("encrypt error: %v", err)
		}

		_, err = encrypt.AesCbcDecrypt(wrongKey, iv, cipherText)
		// Decryption with wrong key should fail due to invalid padding
		if err == nil {
			t.Error("expected error when decrypting with wrong key")
		}
	})

	t.Run("decrypt with wrong IV", func(t *testing.T) {
		key := generateKey(32)
		iv := generateIV()
		wrongIV := generateIV()
		// Make wrongIV different
		for i := range wrongIV {
			wrongIV[i] += 50
		}
		plainText := []byte("hello world")

		cipherText, err := encrypt.AesCbcEncrypt(key, iv, plainText)
		if err != nil {
			t.Fatalf("encrypt error: %v", err)
		}

		_, err = encrypt.AesCbcDecrypt(key, wrongIV, cipherText)
		// Decryption with wrong IV should fail due to invalid padding
		// This is the expected behavior with strict padding validation
		if err == nil {
			t.Error("expected error when decrypting with wrong IV")
		}
	})
}

// =============================================================================
// AES-GCM Tests
// =============================================================================

func TestAesGcmEncrypt(t *testing.T) {
	t.Run("encrypt successfully", func(t *testing.T) {
		key := generateKey(32)
		nonce := generateNonce()
		plainText := []byte("hello world")
		additionalData := []byte("additional data")

		ciphertext, tag, err := encrypt.AesGcmEncrypt(key, nonce, plainText, additionalData)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(ciphertext) != len(plainText) {
			t.Errorf("ciphertext length should equal plaintext length, got: %d", len(ciphertext))
		}
		if len(tag) != 16 { // GCM tag is 16 bytes
			t.Errorf("tag length should be 16, got: %d", len(tag))
		}
	})

	t.Run("encrypt with invalid nonce size", func(t *testing.T) {
		key := generateKey(32)
		nonce := make([]byte, 10) // Invalid nonce size
		plainText := []byte("hello world")

		_, _, err := encrypt.AesGcmEncrypt(key, nonce, plainText, nil)
		if err == nil {
			t.Error("expected error for invalid nonce size")
		}
	})

	t.Run("encrypt and decrypt", func(t *testing.T) {
		key := generateKey(32)
		nonce := generateNonce()
		plainText := []byte("hello world, this is a test!")

		ciphertext, tag, err := encrypt.AesGcmEncrypt(key, nonce, plainText, nil)
		if err != nil {
			t.Fatalf("encrypt error: %v", err)
		}

		decrypted, err := encrypt.AesGcmDecrypt(key, nonce, ciphertext, tag, nil)
		if err != nil {
			t.Fatalf("decrypt error: %v", err)
		}

		if !bytes.Equal(plainText, decrypted) {
			t.Errorf("decrypted text mismatch: expected %s, got %s", plainText, decrypted)
		}
	})

	t.Run("decrypt with wrong key", func(t *testing.T) {
		key := generateKey(32)
		wrongKey := generateKey(32)
		// Make wrongKey different
		for i := range wrongKey {
			wrongKey[i] += 100
		}
		nonce := generateNonce()
		plainText := []byte("hello world")

		ciphertext, tag, err := encrypt.AesGcmEncrypt(key, nonce, plainText, nil)
		if err != nil {
			t.Fatalf("encrypt error: %v", err)
		}

		_, err = encrypt.AesGcmDecrypt(wrongKey, nonce, ciphertext, tag, nil)
		if err == nil {
			t.Error("expected error when decrypting with wrong key")
		}
	})

	t.Run("decrypt with wrong tag", func(t *testing.T) {
		key := generateKey(32)
		nonce := generateNonce()
		plainText := []byte("hello world")

		ciphertext, _, err := encrypt.AesGcmEncrypt(key, nonce, plainText, nil)
		if err != nil {
			t.Fatalf("encrypt error: %v", err)
		}

		wrongTag := make([]byte, 16)
		_, err = encrypt.AesGcmDecrypt(key, nonce, ciphertext, wrongTag, nil)
		if err == nil {
			t.Error("expected error when decrypting with wrong tag")
		}
	})

	t.Run("encrypt with additional data", func(t *testing.T) {
		key := generateKey(32)
		nonce := generateNonce()
		plainText := []byte("hello world")
		additionalData := []byte("additional authenticated data")

		ciphertext, tag, err := encrypt.AesGcmEncrypt(key, nonce, plainText, additionalData)
		if err != nil {
			t.Fatalf("encrypt error: %v", err)
		}

		decrypted, err := encrypt.AesGcmDecrypt(key, nonce, ciphertext, tag, additionalData)
		if err != nil {
			t.Fatalf("decrypt error: %v", err)
		}

		if !bytes.Equal(plainText, decrypted) {
			t.Errorf("decrypted text mismatch: expected %s, got %s", plainText, decrypted)
		}
	})
}

// =============================================================================
// HMAC Tests
// =============================================================================

func TestHmacSha256(t *testing.T) {
	t.Run("generate signature", func(t *testing.T) {
		key := []byte("secret-key")
		data := []byte("hello world")

		signature := encrypt.HmacSha256(key, data)
		if len(signature) != 32 { // SHA256 produces 32 bytes
			t.Errorf("expected signature length 32, got: %d", len(signature))
		}
	})

	t.Run("same key and data produce same signature", func(t *testing.T) {
		key := []byte("secret-key")
		data := []byte("hello world")

		sig1 := encrypt.HmacSha256(key, data)
		sig2 := encrypt.HmacSha256(key, data)

		if !bytes.Equal(sig1, sig2) {
			t.Error("same key and data should produce same signature")
		}
	})

	t.Run("different keys produce different signatures", func(t *testing.T) {
		key1 := []byte("secret-key-1")
		key2 := []byte("secret-key-2")
		data := []byte("hello world")

		sig1 := encrypt.HmacSha256(key1, data)
		sig2 := encrypt.HmacSha256(key2, data)

		if bytes.Equal(sig1, sig2) {
			t.Error("different keys should produce different signatures")
		}
	})

	t.Run("different data produce different signatures", func(t *testing.T) {
		key := []byte("secret-key")
		data1 := []byte("hello world")
		data2 := []byte("hello world!")

		sig1 := encrypt.HmacSha256(key, data1)
		sig2 := encrypt.HmacSha256(key, data2)

		if bytes.Equal(sig1, sig2) {
			t.Error("different data should produce different signatures")
		}
	})

	t.Run("empty key or data", func(t *testing.T) {
		testCases := []struct {
			name string
			key  []byte
			data []byte
		}{
			{"empty key", make([]byte, 0), []byte("hello world")},
			{"empty data", []byte("secret-key"), make([]byte, 0)},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *testing.T) {
				signature := encrypt.HmacSha256(tc.key, tc.data)
				if len(signature) != 32 {
					t.Errorf("expected signature length 32, got: %d", len(signature))
				}
			})
		}
	})

	t.Run("large data", func(t *testing.T) {
		key := []byte("secret-key")
		data := make([]byte, 10000)
		for i := range data {
			data[i] = byte(i % 256)
		}

		signature := encrypt.HmacSha256(key, data)
		if len(signature) != 32 {
			t.Errorf("expected signature length 32, got: %d", len(signature))
		}
	})
}

func TestHmacSha256Verify(t *testing.T) {
	t.Run("verify valid signature", func(t *testing.T) {
		key := []byte("secret-key")
		data := []byte("hello world")
		signature := encrypt.HmacSha256(key, data)

		err := encrypt.HmacSha256Verify(key, data, signature)
		if err != nil {
			t.Errorf("expected nil error, got: %v", err)
		}
	})

	t.Run("verify invalid signature", func(t *testing.T) {
		key := []byte("secret-key")
		data := []byte("hello world")
		wrongSignature := []byte("wrong-signature-1234567890123456")

		err := encrypt.HmacSha256Verify(key, data, wrongSignature)
		if !errors.Is(err, encrypt.ErrInvalidSignature) {
			t.Errorf("expected ErrInvalidSignature, got: %v", err)
		}
	})

	t.Run("verify with wrong key", func(t *testing.T) {
		key := []byte("secret-key")
		wrongKey := []byte("wrong-key")
		data := []byte("hello world")
		signature := encrypt.HmacSha256(key, data)

		err := encrypt.HmacSha256Verify(wrongKey, data, signature)
		if !errors.Is(err, encrypt.ErrInvalidSignature) {
			t.Errorf("expected ErrInvalidSignature, got: %v", err)
		}
	})

	t.Run("verify with wrong data", func(t *testing.T) {
		key := []byte("secret-key")
		data := []byte("hello world")
		wrongData := []byte("hello world!")
		signature := encrypt.HmacSha256(key, data)

		err := encrypt.HmacSha256Verify(key, wrongData, signature)
		if !errors.Is(err, encrypt.ErrInvalidSignature) {
			t.Errorf("expected ErrInvalidSignature, got: %v", err)
		}
	})

	t.Run("verify with empty signature", func(t *testing.T) {
		key := []byte("secret-key")
		data := []byte("hello world")
		emptySignature := make([]byte, 0)

		err := encrypt.HmacSha256Verify(key, data, emptySignature)
		if !errors.Is(err, encrypt.ErrInvalidSignature) {
			t.Errorf("expected ErrInvalidSignature, got: %v", err)
		}
	})

	t.Run("verify with modified signature", func(t *testing.T) {
		key := []byte("secret-key")
		data := []byte("hello world")
		signature := encrypt.HmacSha256(key, data)

		// Modify one byte
		signature[0] ^= 0xFF

		err := encrypt.HmacSha256Verify(key, data, signature)
		if !errors.Is(err, encrypt.ErrInvalidSignature) {
			t.Errorf("expected ErrInvalidSignature, got: %v", err)
		}
	})
}

func TestHmacSha256Equal(t *testing.T) {
	t.Run("equal signatures", func(t *testing.T) {
		key := []byte("secret-key")
		data := []byte("hello world")
		signature := encrypt.HmacSha256(key, data)

		if !encrypt.HmacSha256Equal(key, data, signature) {
			t.Error("expected signatures to be equal")
		}
	})

	t.Run("unequal signatures", func(t *testing.T) {
		key := []byte("secret-key")
		data := []byte("hello world")
		wrongSignature := []byte("wrong-signature-1234567890123456")

		if encrypt.HmacSha256Equal(key, data, wrongSignature) {
			t.Error("expected signatures to be unequal")
		}
	})
}

// =============================================================================
// RSA Tests
// =============================================================================

func generateTestKey(t *testing.T) *rsa.PrivateKey {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("failed to generate RSA key: %v", err)
	}
	return key
}

func TestGenerateRSAKeyPair(t *testing.T) {
	t.Run("generate with default bits", func(t *testing.T) {
		key, err := encrypt.GenerateRSAKeyPair(0)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if key.N.BitLen() != encrypt.DefaultRSAKeyBits {
			t.Errorf("expected key size %d, got: %d", encrypt.DefaultRSAKeyBits, key.N.BitLen())
		}
	})

	t.Run("generate with custom bits", func(t *testing.T) {
		key, err := encrypt.GenerateRSAKeyPair(4096)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if key.N.BitLen() != 4096 {
			t.Errorf("expected key size 4096, got: %d", key.N.BitLen())
		}
	})

	t.Run("generate with negative bits uses default", func(t *testing.T) {
		key, err := encrypt.GenerateRSAKeyPair(-1)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if key.N.BitLen() != encrypt.DefaultRSAKeyBits {
			t.Errorf("expected key size %d, got: %d", encrypt.DefaultRSAKeyBits, key.N.BitLen())
		}
	})
}

func TestRSAEncrypt(t *testing.T) {
	privateKey := generateTestKey(t)
	publicKey := &privateKey.PublicKey

	t.Run("encrypt successfully", func(t *testing.T) {
		plaintext := []byte("hello world")

		ciphertext, err := encrypt.RSAEncrypt(publicKey, plaintext)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(ciphertext) == 0 {
			t.Error("expected non-empty cipher text")
		}
		if bytes.Equal(plaintext, ciphertext) {
			t.Error("cipher text should not equal plaintext")
		}
	})

	t.Run("encrypt with nil public key", func(t *testing.T) {
		plaintext := []byte("hello world")

		_, err := encrypt.RSAEncrypt(nil, plaintext)
		if !errors.Is(err, encrypt.ErrInvalidKey) {
			t.Errorf("expected ErrInvalidKey, got: %v", err)
		}
	})

	t.Run("encrypt empty plaintext", func(t *testing.T) {
		plaintext := make([]byte, 0)

		_, err := encrypt.RSAEncrypt(publicKey, plaintext)
		if !errors.Is(err, encrypt.ErrInvalidPlaintext) {
			t.Errorf("expected ErrInvalidPlaintext, got: %v", err)
		}
	})

	t.Run("encrypt and decrypt", func(t *testing.T) {
		plaintext := []byte("hello world, this is a secret message!")

		ciphertext, err := encrypt.RSAEncrypt(publicKey, plaintext)
		if err != nil {
			t.Fatalf("encrypt error: %v", err)
		}

		decrypted, err := encrypt.RSADecrypt(privateKey, ciphertext)
		if err != nil {
			t.Fatalf("decrypt error: %v", err)
		}

		if !bytes.Equal(plaintext, decrypted) {
			t.Errorf("decrypted text mismatch: expected %s, got %s", plaintext, decrypted)
		}
	})

	t.Run("encrypt large data should fail", func(t *testing.T) {
		// RSA can only encrypt data smaller than the key size
		largePlaintext := make([]byte, 300)

		_, err := encrypt.RSAEncrypt(publicKey, largePlaintext)
		if err == nil {
			t.Error("expected error for large plaintext")
		}
	})
}

func TestRSADecrypt(t *testing.T) {
	privateKey := generateTestKey(t)
	publicKey := &privateKey.PublicKey

	t.Run("decrypt successfully", func(t *testing.T) {
		plaintext := []byte("hello world")
		ciphertext, err := encrypt.RSAEncrypt(publicKey, plaintext)
		if err != nil {
			t.Fatalf("encrypt error: %v", err)
		}

		decrypted, err := encrypt.RSADecrypt(privateKey, ciphertext)
		if err != nil {
			t.Fatalf("decrypt error: %v", err)
		}

		if !bytes.Equal(plaintext, decrypted) {
			t.Errorf("decrypted text mismatch: expected %s, got %s", plaintext, decrypted)
		}
	})

	t.Run("decrypt with nil private key", func(t *testing.T) {
		ciphertext := []byte("some ciphertext")

		_, err := encrypt.RSADecrypt(nil, ciphertext)
		if !errors.Is(err, encrypt.ErrInvalidKey) {
			t.Errorf("expected ErrInvalidKey, got: %v", err)
		}
	})

	t.Run("decrypt empty ciphertext", func(t *testing.T) {
		_, err := encrypt.RSADecrypt(privateKey, make([]byte, 0))
		if !errors.Is(err, encrypt.ErrInvalidCiphertext) {
			t.Errorf("expected ErrInvalidCiphertext, got: %v", err)
		}
	})

	t.Run("decrypt invalid ciphertext", func(t *testing.T) {
		invalidCiphertext := []byte("invalid ciphertext that is not properly encrypted")

		_, err := encrypt.RSADecrypt(privateKey, invalidCiphertext)
		if err == nil {
			t.Error("expected error for invalid ciphertext")
		}
	})
}

func TestRSASign(t *testing.T) {
	privateKey := generateTestKey(t)

	t.Run("sign successfully", func(t *testing.T) {
		data := []byte("data to sign")

		signature, err := encrypt.RSASign(privateKey, data)
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if len(signature) == 0 {
			t.Error("expected non-empty signature")
		}
	})

	t.Run("sign with nil private key", func(t *testing.T) {
		data := []byte("data to sign")

		_, err := encrypt.RSASign(nil, data)
		if !errors.Is(err, encrypt.ErrInvalidKey) {
			t.Errorf("expected ErrInvalidKey, got: %v", err)
		}
	})

	t.Run("sign empty data", func(t *testing.T) {
		_, err := encrypt.RSASign(privateKey, make([]byte, 0))
		if !errors.Is(err, encrypt.ErrInvalidPlaintext) {
			t.Errorf("expected ErrInvalidPlaintext, got: %v", err)
		}
	})

	t.Run("sign and verify", func(t *testing.T) {
		data := []byte("data to sign")

		signature, err := encrypt.RSASign(privateKey, data)
		if err != nil {
			t.Fatalf("sign error: %v", err)
		}

		err = encrypt.RSAVerify(&privateKey.PublicKey, data, signature)
		if err != nil {
			t.Fatalf("verify error: %v", err)
		}
	})
}

func TestRSAVerify(t *testing.T) {
	privateKey := generateTestKey(t)
	publicKey := &privateKey.PublicKey

	t.Run("verify valid signature", func(t *testing.T) {
		data := []byte("data to sign")
		signature, err := encrypt.RSASign(privateKey, data)
		if err != nil {
			t.Fatalf("sign error: %v", err)
		}

		err = encrypt.RSAVerify(publicKey, data, signature)
		if err != nil {
			t.Errorf("unexpected error: %v", err)
		}
	})

	t.Run("verify with nil public key", func(t *testing.T) {
		data := []byte("data to sign")
		signature := []byte("signature")

		err := encrypt.RSAVerify(nil, data, signature)
		if !errors.Is(err, encrypt.ErrInvalidKey) {
			t.Errorf("expected ErrInvalidKey, got: %v", err)
		}
	})

	t.Run("verify with empty signature", func(t *testing.T) {
		data := []byte("data to sign")

		err := encrypt.RSAVerify(publicKey, data, make([]byte, 0))
		if !errors.Is(err, encrypt.ErrInvalidSignature) {
			t.Errorf("expected ErrInvalidSignature, got: %v", err)
		}
	})

	t.Run("verify with wrong data", func(t *testing.T) {
		data := []byte("data to sign")
		wrongData := []byte("wrong data")
		signature, err := encrypt.RSASign(privateKey, data)
		if err != nil {
			t.Fatalf("sign error: %v", err)
		}

		err = encrypt.RSAVerify(publicKey, wrongData, signature)
		if err == nil {
			t.Error("expected error for wrong data")
		}
	})

	t.Run("verify with wrong signature", func(t *testing.T) {
		data := []byte("data to sign")
		wrongSignature := make([]byte, 256)

		err := encrypt.RSAVerify(publicKey, data, wrongSignature)
		if err == nil {
			t.Error("expected error for wrong signature")
		}
	})

	t.Run("verify with modified signature", func(t *testing.T) {
		data := []byte("data to sign")
		signature, err := encrypt.RSASign(privateKey, data)
		if err != nil {
			t.Fatalf("sign error: %v", err)
		}

		// Modify one byte
		signature[0] ^= 0xFF

		err = encrypt.RSAVerify(publicKey, data, signature)
		if err == nil {
			t.Error("expected error for modified signature")
		}
	})
}

// =============================================================================
// Benchmark Tests
// =============================================================================

func BenchmarkAesCbcEncrypt(b *testing.B) {
	key := generateKey(32)
	iv := generateIV()
	largePlainText := make([]byte, 10000)
	b.Run("large plaintext", func(b *testing.B) {
		for b.Loop() {
			_, _ = encrypt.AesCbcEncrypt(key, iv, largePlainText)
		}
	})
}

func BenchmarkAesCbcDecrypt(b *testing.B) {
	key := generateKey(32)
	iv := generateIV()
	plainText := []byte("hello world, this is a benchmark test message!")
	cipherText, _ := encrypt.AesCbcEncrypt(key, iv, plainText)
	b.Run("decrypt", func(b *testing.B) {
		for b.Loop() {
			_, _ = encrypt.AesCbcDecrypt(key, iv, cipherText)
		}
	})
}

func BenchmarkAesGcmEncrypt(b *testing.B) {
	key := generateKey(32)
	nonce := generateNonce()
	largePlainText := make([]byte, 10000)
	b.Run("large plaintext", func(b *testing.B) {
		for b.Loop() {
			_, _, _ = encrypt.AesGcmEncrypt(key, nonce, largePlainText, nil)
		}
	})
}

func BenchmarkAesGcmDecrypt(b *testing.B) {
	key := generateKey(32)
	nonce := generateNonce()
	plainText := []byte("hello world, this is a benchmark test message!")
	cipherText, tag, _ := encrypt.AesGcmEncrypt(key, nonce, plainText, nil)
	b.Run("decrypt", func(b *testing.B) {
		for b.Loop() {
			_, _ = encrypt.AesGcmDecrypt(key, nonce, cipherText, tag, nil)
		}
	})
}

func BenchmarkHmacSha256(b *testing.B) {
	key := []byte("secret-key")
	largeData := make([]byte, 10000)
	b.Run("large data", func(b *testing.B) {
		for b.Loop() {
			_ = encrypt.HmacSha256(key, largeData)
		}
	})
}

func BenchmarkHmacSha256Verify(b *testing.B) {
	key := []byte("secret-key")
	data := []byte("hello world, this is a benchmark test message!")
	signature := encrypt.HmacSha256(key, data)
	b.Run("verify", func(b *testing.B) {
		for b.Loop() {
			_ = encrypt.HmacSha256Verify(key, data, signature)
		}
	})
}

func BenchmarkRSAEncrypt(b *testing.B) {
	privateKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	publicKey := &privateKey.PublicKey
	plaintext := []byte("hello world")
	b.Run("encrypt", func(b *testing.B) {
		for b.Loop() {
			_, _ = encrypt.RSAEncrypt(publicKey, plaintext)
		}
	})
}

func BenchmarkRSADecrypt(b *testing.B) {
	privateKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	publicKey := &privateKey.PublicKey
	plaintext := []byte("hello world")
	ciphertext, _ := encrypt.RSAEncrypt(publicKey, plaintext)
	b.Run("decrypt", func(b *testing.B) {
		for b.Loop() {
			_, _ = encrypt.RSADecrypt(privateKey, ciphertext)
		}
	})
}

func BenchmarkRSASign(b *testing.B) {
	privateKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	data := []byte("data to sign")
	b.Run("sign", func(b *testing.B) {
		for b.Loop() {
			_, _ = encrypt.RSASign(privateKey, data)
		}
	})
}

func BenchmarkRSAVerify(b *testing.B) {
	privateKey, _ := rsa.GenerateKey(rand.Reader, 2048)
	publicKey := &privateKey.PublicKey
	data := []byte("data to sign")
	signature, _ := encrypt.RSASign(privateKey, data)
	b.Run("verify", func(b *testing.B) {
		for b.Loop() {
			_ = encrypt.RSAVerify(publicKey, data, signature)
		}
	})
}

func BenchmarkGenerateRSAKeyPair(b *testing.B) {
	b.Run("2048 bits", func(b *testing.B) {
		for b.Loop() {
			_, _ = encrypt.GenerateRSAKeyPair(2048)
		}
	})
}
