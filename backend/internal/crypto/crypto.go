package crypto

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"math/big"
	"strings"
	"time"

	"golang.org/x/crypto/openpgp"
	"golang.org/x/crypto/openpgp/armor"
	_ "golang.org/x/crypto/ripemd160" 
)

func ComputeHMAC(data string, secret []byte) string {
	h := hmac.New(sha256.New, secret)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

func VerifyHMAC(data, signature string, secret []byte) bool {
	expected := ComputeHMAC(data, secret)
	return hmac.Equal([]byte(expected), []byte(signature))
}

func CardHMACPayload(number, expiry string) string {
	return number + "|" + expiry
}

type PGPEncryptor struct {
	publicKeyRing  openpgp.EntityList
	privateKeyRing openpgp.EntityList
}

func NewPGPEncryptor(publicKeyArmored, privateKeyArmored string) (*PGPEncryptor, error) {
	e := &PGPEncryptor{}
	if publicKeyArmored != "" {
		pub, err := readEntityList(publicKeyArmored)
		if err != nil {
			return nil, fmt.Errorf("parse public key: %w", err)
		}
		e.publicKeyRing = pub
	}
	if privateKeyArmored != "" {
		priv, err := readEntityList(privateKeyArmored)
		if err != nil {
			return nil, fmt.Errorf("parse private key: %w", err)
		}
		e.privateKeyRing = priv
	}
	return e, nil
}

func readEntityList(armored string) (openpgp.EntityList, error) {
	block, err := armor.Decode(strings.NewReader(armored))
	if err != nil {
		return nil, err
	}
	return openpgp.ReadKeyRing(block.Body)
}

func (e *PGPEncryptor) Encrypt(plaintext string) (string, error) {
	if e.publicKeyRing == nil {
		return "", fmt.Errorf("public key not configured")
	}
	buf := new(strings.Builder)
	armorW, err := armor.Encode(buf, "PGP MESSAGE", nil)
	if err != nil {
		return "", err
	}
	w, err := openpgp.Encrypt(armorW, e.publicKeyRing, nil, nil, nil)
	if err != nil {
		return "", err
	}
	if _, err := io.WriteString(w, plaintext); err != nil {
		return "", err
	}
	if err := w.Close(); err != nil {
		return "", err
	}
	if err := armorW.Close(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func (e *PGPEncryptor) Decrypt(ciphertext string) (string, error) {
	if e.privateKeyRing == nil {
		return "", fmt.Errorf("private key not configured")
	}
	block, err := armor.Decode(strings.NewReader(ciphertext))
	if err != nil {
		return "", err
	}
	md, err := openpgp.ReadMessage(block.Body, e.privateKeyRing, nil, nil)
	if err != nil {
		return "", err
	}
	plain, err := io.ReadAll(md.UnverifiedBody)
	if err != nil {
		return "", err
	}
	return string(plain), nil
}

func GenerateCardNumber() (string, error) {
	prefix := "4"
	digits := make([]int, 15)
	for i := range digits {
		n, err := rand.Int(rand.Reader, big.NewInt(10))
		if err != nil {
			return "", err
		}
		digits[i] = int(n.Int64())
	}
	num := prefix
	for _, d := range digits {
		num += fmt.Sprintf("%d", d)
	}
	check := luhnCheckDigit(num)
	return num + fmt.Sprintf("%d", check), nil
}

func GenerateExpiry() string {
	now := time.Now()
	exp := now.AddDate(3, 0, 0)
	return fmt.Sprintf("%02d/%02d", exp.Month(), exp.Year()%100)
}

func GenerateCVV() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(1000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%03d", n.Int64()), nil
}

func luhnCheckDigit(number string) int {
	sum := 0
	double := true
	for i := len(number) - 1; i >= 0; i-- {
		d := int(number[i] - '0')
		if double {
			d *= 2
			if d > 9 {
				d -= 9
			}
		}
		sum += d
		double = !double
	}
	return (10 - (sum % 10)) % 10
}

func ValidateLuhn(number string) bool {
	if len(number) < 13 || len(number) > 19 {
		return false
	}
	for _, c := range number {
		if c < '0' || c > '9' {
			return false
		}
	}
	check := luhnCheckDigit(number[:len(number)-1])
	return int(number[len(number)-1]-'0') == check
}

func MaskCardNumber(number string) string {
	if len(number) < 4 {
		return "****"
	}
	return "**** **** **** " + number[len(number)-4:]
}
