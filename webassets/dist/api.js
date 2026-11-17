export class ApiError extends Error {
    status;
    constructor(message, status) {
        super(message);
        this.name = "ApiError";
        this.status = status;
    }
}
function signalOptions(signal) {
    return signal ? { signal } : {};
}
async function readError(response) {
    try {
        const body = await response.json();
        if (body && typeof body === "object") {
            const obj = body;
            if (typeof obj.error === "string" && obj.error)
                return obj.error;
            if (typeof obj.message === "string" && obj.message)
                return obj.message;
        }
    }
    catch {
    }
    try {
        const text = (await response.text()).trim();
        if (text)
            return text.slice(0, 300);
    }
    catch {
    }
    return `HTTP ${response.status} ${response.statusText}`;
}
async function jsonRequest(url, init, signal) {
    let response;
    try {
        response = await fetch(url, { ...init, ...signalOptions(signal) });
    }
    catch (error) {
        if (error instanceof DOMException && error.name === "AbortError")
            throw error;
        throw new ApiError(`Cannot reach ${url}: ${error instanceof Error ? error.message : String(error)}`);
    }
    if (!response.ok)
        throw new ApiError(await readError(response), response.status);
    try {
        return (await response.json());
    }
    catch (error) {
        throw new ApiError(`Invalid JSON from ${url}: ${error instanceof Error ? error.message : String(error)}`, response.status);
    }
}
export function fetchMeta(signal) {
    return jsonRequest("/api/meta", {}, signal);
}
export function postBake(request, signal) {
    return jsonRequest("/api/bake", {
        method: "POST",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(request),
    }, signal);
}
export function uploadFile(file, signal) {
    const form = new FormData();
    form.append("file", file, file.name);
    return jsonRequest("/api/upload", { method: "POST", body: form }, signal);
}
export async function deleteUpload(id) {
    try {
        await fetch(`/api/upload/${encodeURIComponent(id)}`, { method: "DELETE" });
    }
    catch {
    }
}
export function outputUrl(id) {
    return `/api/output/${encodeURIComponent(id)}`;
}
export async function fetchOutputBlob(id, signal) {
    let response;
    try {
        response = await fetch(outputUrl(id), signalOptions(signal));
    }
    catch (error) {
        if (error instanceof DOMException && error.name === "AbortError")
            throw error;
        throw new ApiError(`Cannot download output: ${error instanceof Error ? error.message : String(error)}`);
    }
    if (!response.ok)
        throw new ApiError(await readError(response), response.status);
    return response.blob();
}
export function messageOf(error) {
    if (error instanceof Error)
        return error.message;
    return String(error);
}
