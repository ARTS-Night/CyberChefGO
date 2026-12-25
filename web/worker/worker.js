// Runs the engine off the page's thread, so a long bake never freezes the UI.
importScripts("./memfs.js", "./wasm_exec.js");

let memory; // the engine's WebAssembly memory, which can grow but never shrink

const ready = (async () => {
  const go = new Go();
  go.env = { TMPDIR: "/tmp" };
  const response = await fetch("./cyberchef.wasm");
  if (!response.ok) throw new Error(`cannot load the engine (HTTP ${response.status})`);
  const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
  memory = instance.exports.mem;
  // main() registers the functions before it first blocks. If the program ever
  // exits (out of memory), report it so the page can start a new worker.
  go.run(instance).then(() => postMessage({ fatal: "the engine stopped unexpectedly" }));
})();

onmessage = async ({ data }) => {
  const { id, type, request, file } = data;
  try {
    await ready;
    if (type === "meta") {
      postMessage({ id, response: cyberchefMeta() });
      return;
    }
    const bytes = file ? new Uint8Array(await file.arrayBuffer()) : null;
    cyberchefBake(request, bytes, (response, output) => postMessage({ id, response, output, memory: memory.buffer.byteLength }, [output.buffer]));
  } catch (error) {
    postMessage({ id, error: String(error?.message ?? error) });
  }
};

// Optical Character Recognition: Tesseract.js, served by this site and loaded on first use.
self.cyberchefOCR = async (image, mode) => {
  const base = new URL("./tesseract/", self.location.href).href;
  if (!self.Tesseract) importScripts(`${base}tesseract.min.js`);
  let fail;
  const failed = new Promise((_, reject) => (fail = reject));
  let worker;
  try {
    worker = await Promise.race([failed, self.Tesseract.createWorker("eng", mode, {
      workerPath: `${base}worker.min.js`,
      corePath: `${base}tesseract-core.wasm.js`,
      langPath: base,
      workerBlobURL: false,
      errorHandler: fail,
    })]);
    const { data } = await Promise.race([failed, worker.recognize(image)]);
    return { text: data.text, confidence: data.confidence };
  } finally {
    worker?.terminate();
  }
};
