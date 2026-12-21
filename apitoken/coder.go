package apitoken

import (
	"bytes"
	"encoding/base64"
	"errors"
	"net/http"
	"reflect"

	"github.com/mrdude/pcc-common"
	"github.com/mrdude/pcc-rpclib-go/apirt"
	"golang.org/x/crypto/nacl/secretbox"
)

var _ Coder = (*defaultCoder)(nil)
var _ Coder = (*encryptingCoder)(nil)

// Coder is responsible for encoding and decoding tokens to strings
type Coder interface {
	EncodeToken(target any) string
	DecodeToken(encodedToken string, target any) (isEmpty bool, err error)
}

type defaultCoder struct {
	enc Encoding
}

func NewUnencryptedCoder(enc Encoding) Coder {
	return &defaultCoder{enc: enc}
}

func (c *defaultCoder) EncodeToken(target any) string {
	if reflect.ValueOf(target).IsNil() {
		return ""
	}

	b, err := c.enc.Encode(target)
	if err != nil {
		panic(err)
	}

	return string(b)
}

func (c *defaultCoder) DecodeToken(encodedToken string, target any) (isEmpty bool, err error) {
	if encodedToken == "" {
		isEmpty = true
	} else {
		isEmpty = false
		err = c.enc.Decode([]byte(encodedToken), target)
		if err != nil {
			err = apirt.NewWrappedException(http.StatusBadRequest, "invalid token", err)
			return
		}
	}

	return
}

type encryptingCoder struct {
	enc     Encoding
	keyName *[20]byte
	key     *[32]byte
}

func NewEncryptingCoder(enc Encoding) Coder {
	var (
		keyName [20]byte
		key     [32]byte
	)
	copy(keyName[:], pcommon.GenerateCryptoRandomBytes(20))
	copy(key[:], pcommon.GenerateCryptoRandomBytes(32))
	return &encryptingCoder{
		enc:     enc,
		keyName: &keyName,
		key:     &key,
	}
}

func (c *encryptingCoder) EncodeToken(target any) string {
	if reflect.ValueOf(target).IsNil() {
		return ""
	}

	// JSON encode
	b, err := c.enc.Encode(target)
	if err != nil {
		panic(err)
	}

	// encrypt
	var nonce [24]byte
	copy(nonce[:], pcommon.GenerateCryptoRandomBytes(24))

	var out []byte
	out = append(out, (*c.keyName)[:]...)
	out = append(out, nonce[:]...)
	out = secretbox.Seal(out, b, &nonce, c.key)

	// base64 encode
	encodedOut := base64.StdEncoding.EncodeToString(out)
	return encodedOut
}

func (c *encryptingCoder) DecodeToken(encodedToken string, target any) (isEmpty bool, err error) {
	if encodedToken == "" {
		isEmpty = true
		return
	}

	// base64 decode
	var b []byte
	b, err = base64.StdEncoding.DecodeString(encodedToken)
	if err != nil {
		err = apirt.NewWrappedException(http.StatusBadRequest, "invalid token", err)
		return
	}

	// decrypt
	var keyName [20]byte
	var nonce [24]byte
	copy(keyName[:], b[:20])
	b = b[20:]
	copy(nonce[:], b[:24])
	b = b[24:]

	if !bytes.Equal(keyName[:], (*c.keyName)[:]) {
		err = errors.New("mismatched keyname")
		err = apirt.NewWrappedException(http.StatusBadRequest, "invalid token", err)
		return
	}

	msg, ok := secretbox.Open(nil, b, &nonce, c.key)
	if !ok {
		err = errors.New("failed to decrypt message")
		err = apirt.NewWrappedException(http.StatusBadRequest, "invalid token", err)
		return
	}

	isEmpty = false
	err = c.enc.Decode(msg, target)
	if err != nil {
		err = apirt.NewWrappedException(http.StatusBadRequest, "invalid token", err)
		return
	}

	return
}
