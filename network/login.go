//   _____            _             _____
//  / ____|          | |           / ____|
// | |     ___  _ __ | |_ _ __ ___| |     __ _ _ __ _ __ ___
// | |    / _ \| '_ \| __| '__/ _ \ |    / _` | '__| '__/ _ \
// | |___| (_) | | | | |_| | | (_) | |___| (_| | |  | | | (_) |
//  \_____\___/|_| |_|\__|_|  \___/ \_____\__,_|_|  |_|  \___/
// author: vk.com/kamacyta

package network

import (
	"bytes"
	"crypto/ecdsa"
	"encoding/base64"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"ControCarro/protocol"
)

const (
	maxLoginBlobSize      = 512 * 1024
	maxLoginChainJSONSize = 128 * 1024
	maxLoginJWTSize       = 256 * 1024
	maxLoginChainTokens   = 8
)

type LoginInfo struct {
	Protocol          int32
	Edition           byte
	GameVersion       string
	Name              string
	UUID              []byte
	XUID              string
	SkinID            string
	SkinData          []byte
	XboxAuthenticated bool
	AuthError         error
}

func ParseLoginPacket(packetData []byte) (LoginInfo, error) {
	return ParseLoginPacketWithRoot(packetData, mojangRootPublicKey, time.Now())
}

func ParseLoginPacketWithRoot(packetData []byte, root *ecdsa.PublicKey, now time.Time) (LoginInfo, error) {
	var out LoginInfo

	if len(packetData) < 7 || packetData[0] != 0x01 {
		return out, fmt.Errorf("too short or wrong packet id")
	}

	stream := protocol.NewReader(packetData[1:])
	out.Protocol = stream.BInt()
	out.Edition = stream.Byte()
	blob := stream.StringLimit(maxLoginBlobSize)
	if stream.Err() != nil {
		return out, fmt.Errorf("invalid login header: %w", stream.Err())
	}
	if len(blob) < 8 {
		return out, fmt.Errorf("invalid login blob")
	}

	inner := bytes.NewBuffer([]byte(blob))
	chainJSON, err := readLoginLIntBlock(inner, maxLoginChainJSONSize)
	if err != nil {
		return out, fmt.Errorf("chain data: %w", err)
	}

	clientToken, err := readLoginLIntBlock(inner, maxLoginJWTSize)
	if err != nil {
		return out, fmt.Errorf("client data: %w", err)
	}
	if inner.Len() != 0 {
		return out, fmt.Errorf("unexpected trailing login data: %d bytes", inner.Len())
	}

	var chain struct {
		Chain []string `json:"chain"`
	}
	if err := json.Unmarshal(chainJSON, &chain); err != nil {
		return out, fmt.Errorf("invalid chain json: %w", err)
	}
	if len(chain.Chain) == 0 || len(chain.Chain) > maxLoginChainTokens {
		return out, fmt.Errorf("invalid chain length %d", len(chain.Chain))
	}

	for _, token := range chain.Chain {
		payload, err := decodeJWTPayload(token)
		if err != nil {
			continue
		}

		extra, _ := payload["extraData"].(map[string]interface{})
		name, _ := extra["displayName"].(string)
		identity, _ := extra["identity"].(string)
		if name != "" {
			name, err = validateLoginName(name)
			if err != nil {
				return out, fmt.Errorf("invalid displayName: %w", err)
			}
			out.Name = name
			if uuid, err := parseLoginUUID(identity); err == nil {
				out.UUID = uuid
			}
			break
		}
	}

	clientData, err := decodeJWTPayload(string(clientToken))
	if err != nil {
		return out, fmt.Errorf("invalid client data jwt: %w", err)
	}
	out.GameVersion, _ = clientData["GameVersion"].(string)
	out.SkinID, _ = clientData["SkinId"].(string)
	skinEncoded, _ := clientData["SkinData"].(string)
	if skinEncoded == "" {
		return out, fmt.Errorf("skin data missing from client jwt")
	}
	out.SkinData, err = decodeClientBase64(skinEncoded)
	if err != nil {
		return out, fmt.Errorf("invalid skin data: %w", err)
	}
	if len(out.SkinData) != 64*32*4 && len(out.SkinData) != 64*64*4 {
		return out, fmt.Errorf("invalid skin size %d", len(out.SkinData))
	}
	if out.SkinID == "" {
		out.SkinID = "Standard_Custom"
	}

	if out.Name == "" {
		return out, fmt.Errorf("displayName missing from JWT chain")
	}

	verified, authErr := verifyXboxLogin(chain.Chain, string(clientToken), root, now)
	out.AuthError = authErr
	if authErr == nil {
		out.XboxAuthenticated = true
		out.Name = verified.Name
		out.UUID = append(out.UUID[:0], verified.UUID...)
		out.XUID = verified.XUID
	}

	return out, nil
}

func decodeClientBase64(v string) ([]byte, error) {
	if data, err := base64.StdEncoding.DecodeString(v); err == nil {
		return data, nil
	}
	if data, err := base64.RawStdEncoding.DecodeString(v); err == nil {
		return data, nil
	}
	return nil, fmt.Errorf("malformed base64")
}

func parseLoginUUID(v string) ([]byte, error) {
	v = strings.ReplaceAll(strings.TrimSpace(v), "-", "")
	if len(v) != 32 {
		return nil, fmt.Errorf("invalid uuid")
	}
	b, err := hex.DecodeString(v)
	if err != nil || len(b) != 16 {
		return nil, fmt.Errorf("invalid uuid")
	}
	return b, nil
}

func readLoginLIntBlock(buf *bytes.Buffer, max int) ([]byte, error) {
	if buf.Len() < 4 {
		return nil, fmt.Errorf("missing length")
	}

	length := binary.LittleEndian.Uint32(buf.Next(4))
	if length > uint32(max) {
		return nil, fmt.Errorf("declared length %d exceeds limit %d", length, max)
	}
	if length > uint32(buf.Len()) {
		return nil, fmt.Errorf("declared length %d exceeds remaining %d", length, buf.Len())
	}

	return append([]byte(nil), buf.Next(int(length))...), nil
}

func decodeJWTPayload(token string) (map[string]interface{}, error) {
	if len(token) == 0 || len(token) > maxLoginJWTSize {
		return nil, fmt.Errorf("jwt size %d exceeds limit", len(token))
	}
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return nil, fmt.Errorf("invalid jwt")
	}

	data, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		data, err = base64.URLEncoding.DecodeString(parts[1])
		if err != nil {
			return nil, err
		}
	}

	var payload map[string]interface{}
	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}

	return payload, nil
}

func validateLoginName(v string) (string, error) {
	if !utf8.ValidString(v) {
		return "", fmt.Errorf("invalid utf-8")
	}
	if v != strings.TrimSpace(v) {
		return "", fmt.Errorf("leading or trailing whitespace")
	}
	if v == "" {
		return "", fmt.Errorf("empty name")
	}
	if utf8.RuneCountInString(v) > 32 {
		return "", fmt.Errorf("name is longer than 32 characters")
	}
	for _, r := range v {
		if r < 0x20 || r == 0x7f || r == '§' {
			return "", fmt.Errorf("forbidden character U+%04X", r)
		}
	}
	return v, nil
}
