import type { BakeRequest, BakeResponse, Meta, UploadInfo } from "./model.js";

export class ApiError extends Error {
  readonly status: number | undefined;

  constructor(message: string, status?: number) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

function signalOptions(signal?: AbortSignal): RequestInit {
  return signal ? { signal } : {};
}

async function readError(response: Response): Promise<string> {
  try {
    const body: unknown = await response.json();
    if (body && typeof body === "object") {
      const obj = body as { error?: unknown; message?: unknown };
      if (typeof obj.error === "string" && obj.error) return obj.error;
      if (typeof obj.message === "string" && obj.message) return obj.message;
    }
  } catch {
    // Fall back to the raw text below.
  }
  try {
    const text = (await response.text()).trim();
    if (text) return text.slice(0, 300);
  } catch {
    // Ignore.
  }
  return `HTTP ${response.status} ${response.statusText}`;
}

async function jsonRequest<T>(url: string, init: RequestInit, signal?: AbortSignal): Promise<T> {
  let response: Response;
  try {
    response = await fetch(url, { ...init, ...signalOptions(signal) });
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") throw error;
    throw new ApiError(`Cannot reach ${url}: ${error instanceof Error ? error.message : String(error)}`);
  }
  if (!response.ok) throw new ApiError(await readError(response), response.status);
  try {
    return (await response.json()) as T;
  } catch (error) {
    throw new ApiError(`Invalid JSON from ${url}: ${error instanceof Error ? error.message : String(error)}`, response.status);
  }
}

export function fetchMeta(signal?: AbortSignal): Promise<Meta> {
  return jsonRequest<Meta>("/api/meta", {}, signal);
}

export function postBake(request: BakeRequest, signal?: AbortSignal): Promise<BakeResponse> {
  return jsonRequest<BakeResponse>(
    "/api/bake",
    {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(request),
    },
    signal,
  );
}

export function uploadFile(file: File, signal?: AbortSignal): Promise<UploadInfo> {
  const form = new FormData();
  form.append("file", file, file.name);
  return jsonRequest<UploadInfo>("/api/upload", { method: "POST", body: form }, signal);
}

/** Best effort: an orphaned temp file is eventually cleaned up by the server. */
export async function deleteUpload(id: string): Promise<void> {
  try {
    await fetch(`/api/upload/${encodeURIComponent(id)}`, { method: "DELETE" });
  } catch {
    // Intentionally ignored.
  }
}

export function outputUrl(id: string): string {
  return `/api/output/${encodeURIComponent(id)}`;
}

/** Full output is fetched ONLY for explicit user actions (copy / output→input). */
export async function fetchOutputBlob(id: string, signal?: AbortSignal): Promise<Blob> {
  let response: Response;
  try {
    response = await fetch(outputUrl(id), signalOptions(signal));
  } catch (error) {
    if (error instanceof DOMException && error.name === "AbortError") throw error;
    throw new ApiError(`Cannot download output: ${error instanceof Error ? error.message : String(error)}`);
  }
  if (!response.ok) throw new ApiError(await readError(response), response.status);
  return response.blob();
}

export function messageOf(error: unknown): string {
  if (error instanceof Error) return error.message;
  return String(error);
}
