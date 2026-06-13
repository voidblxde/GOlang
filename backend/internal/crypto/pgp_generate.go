package crypto

import (
	"bytes"
	"fmt"

	"golang.org/x/crypto/openpgp"
	"golang.org/x/crypto/openpgp/armor"
)

func GeneratePGPKeyPair(name, comment, email string) (publicArmored, privateArmored string, err error) {
	entity, err := openpgp.NewEntity(name, comment, email, nil)
	if err != nil {
		return "", "", fmt.Errorf("generate entity: %w", err)
	}

	var pubBuf bytes.Buffer
	pubWriter, err := armor.Encode(&pubBuf, openpgp.PublicKeyType, nil)
	if err != nil {
		return "", "", err
	}
	if err := entity.Serialize(pubWriter); err != nil {
		return "", "", err
	}
	if err := pubWriter.Close(); err != nil {
		return "", "", err
	}

	var privBuf bytes.Buffer
	privWriter, err := armor.Encode(&privBuf, openpgp.PrivateKeyType, nil)
	if err != nil {
		return "", "", err
	}
	if err := entity.SerializePrivate(privWriter, nil); err != nil {
		return "", "", err
	}
	if err := privWriter.Close(); err != nil {
		return "", "", err
	}

	return pubBuf.String(), privBuf.String(), nil
}
