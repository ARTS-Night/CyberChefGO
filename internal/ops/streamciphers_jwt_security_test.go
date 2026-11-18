package ops_test

import (
	"encoding/base64"
	"testing"

	"cyberchefgo/internal/engine"
)

func jwtToken(header, payload, sig string) string {
	e := base64.RawURLEncoding.EncodeToString
	return e([]byte(header)) + "." + e([]byte(payload)) + "." + sig
}

// JWT Verify must never accept an unsigned token, whatever case the header uses.
func TestJWTVerifyRejectsNoneAlgorithm(t *testing.T) {
	for _, alg := range []string{"none", "None", "NONE", "nOnE"} {
		token := jwtToken(`{"alg":"`+alg+`","typ":"JWT"}`, `{"sub":"x"}`, "")
		if _, _, _, err := bake(t, token, engine.Step{ID: "JWT_Verify", Args: []any{"secret"}}); err == nil {
			t.Errorf("alg %q: unsigned token was accepted", alg)
		}
	}
}

// An HS256 token must not verify against a PEM public key used as the HMAC secret.
func TestJWTVerifyRejectsPEMKeyForHMAC(t *testing.T) {
	token := jwtToken(`{"alg":"HS256","typ":"JWT"}`, `{"sub":"x"}`, "AAAA")
	pem := "-----BEGIN PUBLIC KEY-----\nMFkw\n-----END PUBLIC KEY-----"
	if _, _, _, err := bake(t, token, engine.Step{ID: "JWT_Verify", Args: []any{pem}}); err == nil {
		t.Error("HMAC verification with a PEM key was accepted")
	}
}
