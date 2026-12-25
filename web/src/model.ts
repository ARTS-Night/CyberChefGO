/**
 * Pure, DOM-free data helpers shared by the UI and the node:test suite.
 * This module intentionally has no runtime imports so the compiled ES module
 * can be imported directly (including from a data: URL in tests).
 */

export type Encoding = "utf-8" | "latin1" | "raw";

export type IngredientType =
  | "string"
  | "boolean"
  | "number"
  | "option"
  | "toggleString"
  | "text"
  | "binaryString"
  | "structured";

export interface Ingredient {
  name: string;
  type: IngredientType;
  value: unknown;
  options?: string[];
  min?: number;
  max?: number;
  hint?: string;
}

export interface OpMeta {
  id: string;
  name: string;
  category: string;
  description: string;
  supported: boolean;
  inputType: string;
  outputType: string;
  mode: "stream" | "buffer" | "materialize";
  flowControl: boolean;
  /** Sends data elsewhere, so Auto Bake never runs it. */
  manualBake?: boolean;
  ingredients: Ingredient[];
}

export interface Meta {
  version: string;
  maxUploadBytes: number;
  previewBytes: number;
  autoBakeInputLimit: number;
  operations: OpMeta[];
}

export interface Step {
  id: string;
  args: unknown[];
  disabled?: boolean;
  breakpoint?: boolean;
}

export interface BakeRequest {
  jobId: string;
  source: { kind: "text"; text: string; encoding: Encoding } | { kind: "file"; id: string };
  recipe: Step[];
  inputEncoding: Encoding;
  previewBytes?: number;
  stopAfter?: number;
}

export interface BakeResponse {
  ok: boolean;
  error?: string;
  outputId: string;
  size: number;
  preview: string;
  previewTruncated: boolean;
  inputSize: number;
  durationMs: number;
  stoppedAt: number;
}

export interface UploadInfo {
  id: string;
  size: number;
  name: string;
}

/** Clone JSON-like values without keeping references to schema/recipe data. */
function clone<T>(value: T): T {
  if (Array.isArray(value)) return value.map((item) => clone(item)) as T;
  if (value !== null && typeof value === "object") {
    const out: Record<string, unknown> = {};
    for (const [key, item] of Object.entries(value as Record<string, unknown>)) {
      out[key] = clone(item);
    }
    return out as T;
  }
  return value;
}

/**
 * Move an item from `from` to `to`. `to` is the index in the array AFTER the
 * removal (standard splice semantics), which makes drag/drop arithmetic easy.
 */
export function reorder<T>(items: readonly T[], from: number, to: number): T[] {
  const result = items.slice();
  if (!Number.isInteger(from) || !Number.isInteger(to) || from < 0 || from >= result.length) {
    return result;
  }
  const [item] = result.splice(from, 1);
  const target = Math.max(0, Math.min(to, result.length));
  result.splice(target, 0, item);
  return result;
}

export function toggleDisabled(step: Step): Step {
  return step.disabled ? { ...step, disabled: false } : { ...step, disabled: true };
}

export function toggleBreakpoint(step: Step): Step {
  return step.breakpoint ? { ...step, breakpoint: false } : { ...step, breakpoint: true };
}

/** Build the argument array for an operation from its ingredient schema. */
export function defaultArgs(op: OpMeta): unknown[] {
  const ingredients: Ingredient[] = Array.isArray(op.ingredients) ? op.ingredients : [];
  return ingredients.map((ing) => {
    if (ing.value !== undefined && ing.value !== null) return clone(ing.value);
    switch (ing.type) {
      case "boolean":
        return false;
      case "number":
        return typeof ing.min === "number" ? ing.min : 0;
      case "option":
        return ing.options && ing.options.length > 0 ? ing.options[0] : "";
      case "toggleString":
        return { option: ing.options && ing.options.length > 0 ? ing.options[0] : "", string: "" };
      case "structured":
        return {};
      default:
        return "";
    }
  });
}

/** Official CyberChef recipe shape: [{op, args}] with optional flags. */
export function serializeRecipe(steps: readonly Step[]): string {
  const out = steps.map((step) => {
    const entry: Record<string, unknown> = {
      op: step.id,
      args: clone(Array.isArray(step.args) ? step.args : []),
    };
    if (step.disabled) entry.disabled = true;
    if (step.breakpoint) entry.breakpoint = true;
    return entry;
  });
  return JSON.stringify(out, null, 2);
}

/** Accept official [{op,args}] and our own [{id,args}] / {recipe:[...]} shapes. */
export function parseRecipe(text: string): Step[] {
  const parsed: unknown = JSON.parse(text);
  const raw: unknown[] | null =
    Array.isArray(parsed) ? parsed
    : parsed !== null && typeof parsed === "object" && Array.isArray((parsed as { recipe?: unknown }).recipe)
      ? (parsed as { recipe: unknown[] }).recipe
      : null;
  if (!raw) throw new Error("Recipe must be a JSON array of operations");

  return raw.map((entry, index) => {
    if (entry === null || typeof entry !== "object" || Array.isArray(entry)) {
      throw new Error(`Step ${index + 1} is not an object`);
    }
    const obj = entry as Record<string, unknown>;
    const id = typeof obj.op === "string" ? obj.op : typeof obj.id === "string" ? obj.id : "";
    if (!id) throw new Error(`Step ${index + 1} has no operation id`);
    const step: Step = {
      id,
      args: Array.isArray(obj.args) ? clone(obj.args) : [],
    };
    if (obj.disabled === true) step.disabled = true;
    if (obj.breakpoint === true) step.breakpoint = true;
    return step;
  });
}

function utf8Bytes(text: string): Uint8Array {
  if (typeof TextEncoder !== "undefined") return new TextEncoder().encode(text);
  const out: number[] = [];
  for (let i = 0; i < text.length; i++) out.push(text.charCodeAt(i) & 0xff);
  return Uint8Array.from(out);
}

/** Encode text the same way the UI asks the backend to interpret it. */
export function encodeText(text: string, encoding: Encoding): Uint8Array {
  if (encoding === "utf-8") return utf8Bytes(text);
  // "raw" and "latin1" both treat each code unit as one byte here.
  const out = new Uint8Array(text.length);
  for (let i = 0; i < text.length; i++) out[i] = text.charCodeAt(i) & 0xff;
  return out;
}

/** Deterministic classic hex dump with offsets and ASCII column. */
export function escapeHexPreview(input: string | Uint8Array | ArrayBuffer | number[], maxBytes = 8192): string {
  const bytes: Uint8Array =
    input instanceof Uint8Array ? input
    : input instanceof ArrayBuffer ? new Uint8Array(input)
    : Array.isArray(input) ? Uint8Array.from(input)
    : utf8Bytes(input);
  const limit = Number.isFinite(maxBytes) ? Math.max(0, Math.floor(maxBytes)) : 8192;
  const shown = bytes.subarray(0, limit);
  const lines: string[] = [];
  for (let offset = 0; offset < shown.length; offset += 16) {
    const chunk = shown.subarray(offset, offset + 16);
    let hex = "";
    let ascii = "";
    for (let i = 0; i < 16; i++) {
      hex += i < chunk.length ? chunk[i].toString(16).padStart(2, "0") + " " : "   ";
    }
    for (const byte of chunk) {
      ascii += byte >= 0x20 && byte <= 0x7e ? String.fromCharCode(byte) : ".";
    }
    lines.push(offset.toString(16).padStart(8, "0") + "  " + hex + " " + ascii);
  }
  if (bytes.length > limit) {
    lines.push(`... ${bytes.length - limit} more bytes (${bytes.length} total) — download for full data`);
  }
  return lines.join("\n");
}
