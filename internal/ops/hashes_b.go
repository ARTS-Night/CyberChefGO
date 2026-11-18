package ops

import "cyberchefgo/internal/engine"

// registerHashesB registers: Hashes (HMAC, CMAC, CRC, fuzzy hashes, bcrypt, Argon2, Ascon and similar).
func registerHashesB(reg *engine.Registry) {
	registerHashesBMACs(reg)
	registerHashesBCRC(reg)
	registerHashesBSmall(reg)
	registerHashesBAllHashes(reg)
	registerHashesBFuzzy(reg)
	registerHashesBPwd(reg)
	registerAscon(reg)
}
