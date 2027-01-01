package studio

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"math/big"

	"github.com/vaghty/Link/apps/api/internal/core"
	"golang.org/x/crypto/bcrypt"
)

const passwordCost = 12

// Identity is explicitly injected in provider mode. The synthetic handlers
// have no key, cannot open real challenges and never queue a real SMS.
type Identity struct {
	key       []byte
	box       cipher.AEAD
	dummyHash []byte
}

func NewIdentity(key []byte) (*Identity, error) {
	if len(key) != 32 {
		return nil, errors.New("identity key must be 32 random bytes")
	}
	id := &Identity{key: append([]byte(nil), key...)}
	block, err := aes.NewCipher(id.mac("identity-encryption"))
	if err != nil {
		return nil, err
	}
	id.box, err = cipher.NewGCMWithRandomNonce(block)
	if err != nil {
		return nil, err
	}
	// Unknown logins take the same password verification path as known ones.
	id.dummyHash, err = bcrypt.GenerateFromPassword(id.mac("unknown-admin"), passwordCost)
	if err != nil {
		return nil, err
	}
	return id, nil
}

func (id *Identity) Handlers() map[string]core.Handler {
	return map[string]core.Handler{
		"post_otp": id.issueOTP, "post_verify": id.verifyOTP,
		"put_devices_device": id.device, "delete_devices_device": id.device,
		"post_admin_login": id.adminLogin, "delete_admin_session": adminLogout,
	}
}

func (id *Identity) mac(text string) []byte {
	h := hmac.New(sha256.New, id.key)
	h.Write([]byte(text))
	return h.Sum(nil)
}

func (id *Identity) digest(challenge, mobile, code string) []byte {
	return id.mac("otp/" + challenge + "/" + mobile + "/" + code)
}

func newCode() (string, error) {
	n, err := rand.Int(rand.Reader, big.NewInt(100000))
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%05d", n.Int64()), nil
}

// Only the worker needs plaintext, and only while delivering this challenge.
func (id *Identity) OpenOTP(challenge, mobile string, ciphertext []byte) (string, error) {
	code, err := id.box.Open(nil, nil, ciphertext, []byte("otp/"+challenge+"/"+mobile))
	return string(code), err
}
