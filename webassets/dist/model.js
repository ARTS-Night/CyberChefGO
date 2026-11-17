function clone(value) {
    if (Array.isArray(value))
        return value.map((item) => clone(item));
    if (value !== null && typeof value === "object") {
        const out = {};
        for (const [key, item] of Object.entries(value)) {
            out[key] = clone(item);
        }
        return out;
    }
    return value;
}
export function reorder(items, from, to) {
    const result = items.slice();
    if (!Number.isInteger(from) || !Number.isInteger(to) || from < 0 || from >= result.length) {
        return result;
    }
    const [item] = result.splice(from, 1);
    const target = Math.max(0, Math.min(to, result.length));
    result.splice(target, 0, item);
    return result;
}
export function toggleDisabled(step) {
    return step.disabled ? { ...step, disabled: false } : { ...step, disabled: true };
}
export function toggleBreakpoint(step) {
    return step.breakpoint ? { ...step, breakpoint: false } : { ...step, breakpoint: true };
}
export function defaultArgs(op) {
    const ingredients = Array.isArray(op.ingredients) ? op.ingredients : [];
    return ingredients.map((ing) => {
        if (ing.value !== undefined && ing.value !== null)
            return clone(ing.value);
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
export function serializeRecipe(steps) {
    const out = steps.map((step) => {
        const entry = {
            op: step.id,
            args: clone(Array.isArray(step.args) ? step.args : []),
        };
        if (step.disabled)
            entry.disabled = true;
        if (step.breakpoint)
            entry.breakpoint = true;
        return entry;
    });
    return JSON.stringify(out, null, 2);
}
export function parseRecipe(text) {
    const parsed = JSON.parse(text);
    const raw = Array.isArray(parsed) ? parsed
        : parsed !== null && typeof parsed === "object" && Array.isArray(parsed.recipe)
            ? parsed.recipe
            : null;
    if (!raw)
        throw new Error("Recipe must be a JSON array of operations");
    return raw.map((entry, index) => {
        if (entry === null || typeof entry !== "object" || Array.isArray(entry)) {
            throw new Error(`Step ${index + 1} is not an object`);
        }
        const obj = entry;
        const id = typeof obj.op === "string" ? obj.op : typeof obj.id === "string" ? obj.id : "";
        if (!id)
            throw new Error(`Step ${index + 1} has no operation id`);
        const step = {
            id,
            args: Array.isArray(obj.args) ? clone(obj.args) : [],
        };
        if (obj.disabled === true)
            step.disabled = true;
        if (obj.breakpoint === true)
            step.breakpoint = true;
        return step;
    });
}
function utf8Bytes(text) {
    if (typeof TextEncoder !== "undefined")
        return new TextEncoder().encode(text);
    const out = [];
    for (let i = 0; i < text.length; i++)
        out.push(text.charCodeAt(i) & 0xff);
    return Uint8Array.from(out);
}
export function encodeText(text, encoding) {
    if (encoding === "utf-8")
        return utf8Bytes(text);
    const out = new Uint8Array(text.length);
    for (let i = 0; i < text.length; i++)
        out[i] = text.charCodeAt(i) & 0xff;
    return out;
}
export function escapeHexPreview(input, maxBytes = 8192) {
    const bytes = input instanceof Uint8Array ? input
        : input instanceof ArrayBuffer ? new Uint8Array(input)
            : Array.isArray(input) ? Uint8Array.from(input)
                : utf8Bytes(input);
    const limit = Number.isFinite(maxBytes) ? Math.max(0, Math.floor(maxBytes)) : 8192;
    const shown = bytes.subarray(0, limit);
    const lines = [];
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
