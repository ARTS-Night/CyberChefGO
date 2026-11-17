import test from "node:test";
import assert from "node:assert/strict";
import { readFile } from "node:fs/promises";

// The compiled module is a self-contained ES module (no runtime imports), so a
// data: URL lets node:test load it without an extra package.json type field.
const source = await readFile(new URL("../../webassets/dist/model.js", import.meta.url), "utf8");
const model = await import("data:text/javascript;base64," + Buffer.from(source).toString("base64"));
const { reorder, defaultArgs, serializeRecipe, parseRecipe, escapeHexPreview } = model;

function op(ingredients = []) {
  return {
    id: "To_Base64",
    name: "To Base64",
    category: "Data format",
    description: "Encodes to Base64",
    supported: true,
    inputType: "byte[]",
    outputType: "string",
    mode: "stream",
    flowControl: false,
    ingredients,
  };
}

test("reorder moves items with splice semantics", () => {
  const items = ["a", "b", "c", "d"];
  assert.deepEqual(reorder(items, 0, 2), ["b", "c", "a", "d"]);
  assert.deepEqual(reorder(items, 3, 0), ["d", "a", "b", "c"]);
  assert.deepEqual(reorder(items, 1, 1), items);
  assert.deepEqual(items, ["a", "b", "c", "d"], "input array is not mutated");
  assert.deepEqual(reorder(items, 9, 0), items, "invalid index is a no-op");
});

test("defaultArgs follows ingredient schema types and defaults", () => {
  const ingredients = [
    { name: "Alphabet", type: "string", value: "A-Za-z0-9+/=" },
    { name: "Remove", type: "boolean", value: true },
    { name: "Lines", type: "number", value: 0, min: 0, max: 100 },
    { name: "Delimiter", type: "option", options: ["Space", "None"] },
    { name: "Scheme", type: "toggleString", options: ["Standard", "Hex"] },
    { name: "Script", type: "text" },
    { name: "Config", type: "structured" },
  ];
  assert.deepEqual(defaultArgs(op(ingredients)), [
    "A-Za-z0-9+/=",
    true,
    0,
    "Space",
    { option: "Standard", string: "" },
    "",
    {},
  ]);
});

test("serializeRecipe emits official shape and round-trips flags", () => {
  const steps = [
    { id: "To_Hex", args: ["Space", 0] },
    { id: "From_Hex", args: ["Space"], disabled: true, breakpoint: true },
  ];
  const json = serializeRecipe(steps);
  const parsed = JSON.parse(json);
  assert.equal(parsed[0].op, "To_Hex");
  assert.deepEqual(parsed[0].args, ["Space", 0]);
  assert.equal("disabled" in parsed[0], false);
  assert.deepEqual(parseRecipe(json), steps);
});

test("parseRecipe accepts our id-based format and rejects malformed input", () => {
  assert.deepEqual(
    parseRecipe('[{"id":"ROT13","args":[13],"breakpoint":true}]'),
    [{ id: "ROT13", args: [13], breakpoint: true }],
  );
  assert.throws(() => parseRecipe("not json"), SyntaxError);
  assert.throws(() => parseRecipe('[{"args":[]}]'), /operation id/);
  assert.throws(() => parseRecipe('{"recipe":{}}'), /array/);
});

test("escapeHexPreview renders offsets, ASCII and a truncation marker", () => {
  const dump = escapeHexPreview("Hi!", 16);
  assert.match(dump, /^00000000  48 69 21\s+Hi!$/m);
  assert.equal(dump.split("\n").length, 1);

  const capped = escapeHexPreview(Uint8Array.from([1, 2, 3]), 2);
  assert.match(capped, /01 02/);
  assert.match(capped, /1 more bytes \(3 total\)/);
  assert.equal(escapeHexPreview(""), "");
});
