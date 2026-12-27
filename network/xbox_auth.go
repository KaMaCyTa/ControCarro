//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package network

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/sha512"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"math/big"
	"strings"
	"time"
)

const mojangPublicKeyBase64 = "MHYwEAYHKoZIzj0CAQYFK4EEACIDYgAE8ELkixyLcwlZryUQcu1TvPOmI2B7vX83ndnWRUaXm74wFfa5f/lwQNTfrLVHa2PmenpGI6JhIMUJaWZrjmMj90NoKNFSNBuKdm8rYiXsfaz3K36x/1U26HpG0ZxK/V1V"

type xboxIdentity struct {
	Name string
	UUID []byte
	XUID string
	Key  *ecdsa.PublicKey
}

var mojangRootPublicKey = func() *ecdsa.PublicKey {
	key, err := parseP384PublicKey(mojangPublicKeyBase64)
	if err != nil {
		panic(err)
	}
	return key
}()

func verifyXboxLogin(chain []string, clientToken string, root *ecdsa.PublicKey, now time.Time) (xboxIdentity, error) {
	var identity xboxIdentity
	if root == nil || !isP384Key(root) {
		return identity, fmt.Errorf("invalid xbox root key")
	}
	if len(chain) == 0 || len(chain) > maxLoginChainTokens {
		return identity, fmt.Errorf("invalid xbox chain length %d", len(chain))
	}

	remaining := append([]string(nil), chain...)
	currentKey := root

	for len(remaining) > 0 {
		matched := -1
		var matchedPayload map[string]interface{}
		var nextKey *ecdsa.PublicKey

		for i, token := range remaining {
			payload, err := verifyES384JWT(token, currentKey)
			if err != nil {
				continue
			}
			if err := validateXboxTokenTime(payload, now); err != nil {
				continue
			}
			keyText, _ := payload["identityPublicKey"].(string)
			if keyText == "" {
				continue
			}
			key, err := parseP384PublicKey(keyText)
			if err != nil {
				continue
			}
			matched = i
			matchedPayload = payload
			nextKey = key
			break
		}

		if matched < 0 {
			return xboxIdentity{}, fmt.Errorf("xbox chain signature validation failed")
		}

		if extra, ok := matchedPayload["extraData"].(map[string]interface{}); ok {
			if name, _ := extra["displayName"].(string); name != "" {
				validated, err := validateLoginName(name)
				if err != nil {
					return xboxIdentity{}, fmt.Errorf("invalid authenticated displayName: %w", err)
				}
				identity.Name = validated
			}
			if uuidText, _ := extra["identity"].(string); uuidText != "" {
				if uuid, err := parseLoginUUID(uuidText); err == nil {
					identity.UUID = uuid
				}
			}
			if xuid, _ := extra["XUID"].(string); xuid != "" {
				identity.XUID = strings.TrimSpace(xuid)
			}
		}

		currentKey = nextKey
		remaining = append(remaining[:matched], remaining[matched+1:]...)
	}

	if _, err := verifyES384JWT(clientToken, currentKey); err != nil {
		return xboxIdentity{}, fmt.Errorf("client data signature validation failed: %w", err)
	}
	if identity.Name == "" {
		return xboxIdentity{}, fmt.Errorf("authenticated displayName missing")
	}
	if len(identity.UUID) != 16 {
		return xboxIdentity{}, fmt.Errorf("authenticated identity uuid missing")
	}

	identity.Key = currentKey
	return identity, nil
}

func validateXboxTokenTime(payload map[string]interface{}, now time.Time) error {
	nbf, ok := numericClaim(payload, "nbf")
	if !ok {
		return fmt.Errorf("nbf claim missing")
	}
	exp, ok := numericClaim(payload, "exp")
	if !ok {
		return fmt.Errorf("exp claim missing")
	}
	nowUnix := now.Unix()
	if nbf > nowUnix {
		return fmt.Errorf("token not valid yet")
	}
	if exp <= nowUnix {
		return fmt.Errorf("token expired")
	}
	return nil
}

func numericClaim(payload map[string]interface{}, key string) (int64, bool) {
	value, ok := payload[key]
	if !ok {
		return 0, false
	}
	switch v := value.(type) {
	case float64:
		return int64(v), true
	case json.Number:
		n, err := v.Int64()
		return n, err == nil
	default:
		return 0, false
	}
}

func verifyES384JWT(token string, key *ecdsa.PublicKey) (map[string]interface{}, error) {
	if key == nil || !isP384Key(key) {
		return nil, fmt.Errorf("verification key is not P-384")
	}
	if len(token) == 0 || len(token) > maxLoginJWTSize {
		return nil, fmt.Errorf("jwt size %d exceeds limit", len(token))
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid jwt")
	}

	headerBytes, err := decodeBase64URL(parts[0])
	if err != nil {
		return nil, fmt.Errorf("invalid jwt header: %w", err)
	}
	var header map[string]interface{}
	if err := json.Unmarshal(headerBytes, &header); err != nil {
		return nil, fmt.Errorf("invalid jwt header json: %w", err)
	}
	if alg, _ := header["alg"].(string); alg != "ES384" {
		return nil, fmt.Errorf("unsupported jwt algorithm %q", alg)
	}

	payloadBytes, err := decodeBase64URL(parts[1])
	if err != nil {
		return nil, fmt.Errorf("invalid jwt payload: %w", err)
	}
	signature, err := decodeBase64URL(parts[2])
	if err != nil {
		return nil, fmt.Errorf("invalid jwt signature: %w", err)
	}
	if len(signature) != 96 {
		return nil, fmt.Errorf("invalid ES384 signature length %d", len(signature))
	}

	digest := sha512.Sum384([]byte(parts[0] + "." + parts[1]))
	r := new(big.Int).SetBytes(signature[:48])
	s := new(big.Int).SetBytes(signature[48:])
	if !ecdsa.Verify(key, digest[:], r, s) {
		return nil, fmt.Errorf("invalid ES384 signature")
	}

	var payload map[string]interface{}
	decoder := json.NewDecoder(strings.NewReader(string(payloadBytes)))
	decoder.UseNumber()
	if err := decoder.Decode(&payload); err != nil {
		return nil, fmt.Errorf("invalid jwt payload json: %w", err)
	}
	return payload, nil
}

func parseP384PublicKey(encoded string) (*ecdsa.PublicKey, error) {
	der, err := decodeStandardBase64(strings.TrimSpace(encoded))
	if err != nil {
		return nil, fmt.Errorf("invalid public key base64: %w", err)
	}
	parsed, err := x509.ParsePKIXPublicKey(der)
	if err != nil {
		return nil, fmt.Errorf("invalid public key DER: %w", err)
	}
	key, ok := parsed.(*ecdsa.PublicKey)
	if !ok || !isP384Key(key) {
		return nil, fmt.Errorf("identity public key must be ECDSA P-384")
	}
	return key, nil
}

func isP384Key(key *ecdsa.PublicKey) bool {
	return key != nil && key.Curve != nil && key.Curve.Params().Name == elliptic.P384().Params().Name && key.Curve.Params().BitSize == 384
}

func decodeBase64URL(value string) ([]byte, error) {
	if data, err := base64.RawURLEncoding.DecodeString(value); err == nil {
		return data, nil
	}
	return base64.URLEncoding.DecodeString(value)
}

func decodeStandardBase64(value string) ([]byte, error) {
	if data, err := base64.StdEncoding.DecodeString(value); err == nil {
		return data, nil
	}
	return base64.RawStdEncoding.DecodeString(value)
}
