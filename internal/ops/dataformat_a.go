package ops

import "cyberchefgo/internal/engine"

// registerDataFormatA registers the Data format operations assigned to group A.
func registerDataFormatA(reg *engine.Registry) {
	registerDataFormatABases(reg)
	registerDataFormatABytes(reg)
	registerDataFormatAText(reg)
}
