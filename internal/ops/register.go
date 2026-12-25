package ops

import (
	"cyberchefgo/internal/catalog"
	"cyberchefgo/internal/engine"
)

// flowControlNames are official operations that change recipe execution. They
// are registered as explicit errors rather than being silently skipped.
var flowControlNames = map[string]bool{
	"Magic": true, "Fork": true, "Subsection": true, "Merge": true,
	"Register": true, "Label": true, "Jump": true,
	"Conditional Jump": true, "Return": true,
}

// NewRegistry builds the full catalogue: implemented operations plus explicit
// unsupported stubs for every other official operation.
func NewRegistry() *engine.Registry {
	reg := engine.NewRegistry()
	registerEncoding(reg)
	registerCrypto(reg)
	registerCompression(reg)
	registerText(reg)
	registerHashesExtra(reg)
	registerEncodingExtra(reg)
	registerClassicCiphers(reg)
	registerArithExtra(reg)
	registerTextExtra(reg)
	registerOtherExtra(reg)
	registerMiscExtra(reg)
	registerSymmetricExtra(reg)
	registerPubKeyExtra(reg)
	registerExtractorsExtra(reg)
	registerForensicsExtra(reg)
	registerHashesA(reg)
	registerHashesB(reg)
	registerDataFormatA(reg)
	registerDataFormatB(reg)
	registerBlockCiphers(reg)
	registerStreamCiphers(reg)
	registerCipherMachines(reg)
	registerPGPPubKey(reg)
	registerNetworking(reg)
	registerExtractorsMore(reg)
	registerUtilsMore(reg)
	registerOtherMore(reg)
	registerMultimedia(reg)
	registerCompressionMore(reg)
	registerCodeTidy(reg)
	registerFinalA(reg)
	registerFinalB(reg)
	registerFinalC(reg)
	registerFinalD(reg)
	registerFinalE(reg)
	registerFinalF(reg)
	registerFinalG(reg)
	registerOCRPlaceholder(reg)
	registerSnefru(reg)

	engine.RegisterFlow(reg)
	for _, official := range catalog.List() {
		id := catalog.ID(official.Name)
		if _, exists := reg.Get(id); exists {
			continue
		}
		reg.AddUnsupported(id, official.Name, official.Category, flowControlNames[official.Name])
	}
	return reg
}
