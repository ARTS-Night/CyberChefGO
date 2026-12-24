// Runs the engine off the page's thread, so a long bake never freezes the UI.
importScripts("./memfs.js", "./wasm_exec.js");

const ready = (async () => {
  const go = new Go();
  go.env = { TMPDIR: "/tmp" };
  const response = await fetch("./cyberchef.wasm");
  if (!response.ok) throw new Error(`cannot load the engine (HTTP ${response.status})`);
  const { instance } = await WebAssembly.instantiate(await response.arrayBuffer(), go.importObject);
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
    cyberchefBake(request, bytes, (response, output) => postMessage({ id, response, output }, [output.buffer]));
  } catch (error) {
    postMessage({ id, error: String(error?.message ?? error) });
  }
};
