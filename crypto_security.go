package go126demo

import (
	"crypto/des"
	"crypto/md5"
	"crypto/rand"
	"crypto/rc4"
	"crypto/sha1"
	"fmt"
	"io"
	"math/big"
	"net"
	"os"
)

// ============================================================
// Go 1.26: crypto changes — random params ignored, HPKE, post-quantum TLS
// Note: crypto/hpke is new in 1.26 but requires runtime support.
// Below we show crypto patterns with intentional security issues.
// ============================================================

// GOOD: Using crypto/rand properly
func GenerateRandomBytes(n int) ([]byte, error) {
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		return nil, err
	}
	return b, nil
}

// GOOD: Using crypto/rand.Int
func GenerateRandomBigInt(max *big.Int) (*big.Int, error) {
	return rand.Int(rand.Reader, max)
}

// -------------------------------------------------------
// SECURITY ISSUES: GSC / GO-S series
// -------------------------------------------------------

// GSC-G101 / GO-S: Hardcoded credentials (multiple patterns)
var apiKey = "sk-1234567890abcdef"                                                 // BAD: hardcoded API key
var password = "super_secret_password_123"                                         // BAD: hardcoded password
var dbConnectionString = "postgres://admin:password123@localhost:5432/production"   // BAD: hardcoded DB creds

// GSC-G401 / GO-S1030: Use of DES — weak/deprecated cipher
func WeakDES(key []byte) ([]byte, error) {
	block, err := des.NewCipher(key) // BAD: DES is weak, use AES
	if err != nil {
		return nil, err
	}
	dst := make([]byte, block.BlockSize())
	block.Encrypt(dst, key[:block.BlockSize()])
	return dst, nil
}

// GSC-G401 / GO-S1031: Use of RC4 — broken stream cipher
func WeakRC4(key []byte, data []byte) ([]byte, error) {
	cipher, err := rc4.NewCipher(key) // BAD: RC4 is broken
	if err != nil {
		return nil, err
	}
	dst := make([]byte, len(data))
	cipher.XORKeyStream(dst, data)
	return dst, nil
}

// GSC-G401 / GO-S1032: Use of MD5 — cryptographically broken hash
func WeakMD5(data []byte) []byte {
	h := md5.Sum(data) // BAD: MD5 is broken for security use
	return h[:]
}

// GSC-G401 / GO-S1033: Use of SHA1 — weak hash for security
func WeakSHA1(data []byte) []byte {
	h := sha1.Sum(data) // BAD: SHA1 is weak for security use
	return h[:]
}

// GSC-G102 / GO-S: Bind to all interfaces
func InsecureListener() (net.Listener, error) {
	return net.Listen("tcp", "0.0.0.0:8080") // BAD: binds to all interfaces
}

// GO-S / GSC: Error value ignored from critical operation
func BadIOCopy(dst io.Writer, src io.Reader) {
	io.Copy(dst, src) // BAD: ignoring error return from io.Copy
}

// GO-S / SCC: fmt.Errorf wrapping fmt.Sprintf (redundant)
func BadErrorFormat(name string) error {
	return fmt.Errorf(fmt.Sprintf("user %s not found", name)) // BAD: use fmt.Errorf directly
}

// GOOD: Proper error formatting
func GoodErrorFormat(name string) error {
	return fmt.Errorf("user %s not found", name)
}

// GO-S: Reading environment variable for credential — but with fallback to hardcoded
func GetAPIKey() string {
	key := os.Getenv("API_KEY")
	if key == "" {
		key = "default-api-key-12345" // BAD: hardcoded fallback credential
	}
	return key
}

// GSC-G304 / GO-S2001: File path from user input (path traversal)
func ReadUserFile(userPath string) ([]byte, error) {
	return os.ReadFile(userPath) // BAD: unsanitized user input used as file path
}

// GO-S / SCC: Creating temp file with insecure permissions
func WriteTempFile(data []byte) error {
	return os.WriteFile("/tmp/sensitive_data.txt", data, 0777) // BAD: world-readable/writable
}
