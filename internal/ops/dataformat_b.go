package ops

import "cyberchefgo/internal/engine"

// registerDataFormatB registers the Data format operations implemented in the
// dataformat_b_* files: structured formats (CSV, YAML, CBOR, MessagePack,
// Avro, Rison, AMF), DER/PEM/TLV parsing and text encodings.
func registerDataFormatB(reg *engine.Registry) {
	registerDataFormatBStructured(reg)
	registerDataFormatBBinary(reg)
	registerDataFormatBText(reg)
	registerDataFormatBAMF(reg)
}
