import type { BakeRequest, BakeResponse, Meta, UploadInfo } from "./model.js";

export class ApiError extends Error {
  readonly status: number | undefined;

  constructor(message: string, status?: number) {
    super(message);
    this.name = "ApiError";
    this.status = status;
  }
}

// The engine runs as WebAssembly in a worker; files and outputs stay in this page.

/** Matches engine.MaxBakeDuration; the worker is restarted past it. */
const BAKE_TIMEOUT_MS = 60_000;

/** An engine grown past this is replaced when idle: that is the only way to free its memory. */
const ENGINE_MEMORY_LIMIT = 256 * 1024 * 1024;

interface Message {
  id: number;
  type: "meta" | "bake";
  request?: string;
  file?: File | undefined;
}
interface Reply {
  id?: number;
  response?: string;
  output?: Uint8Array<ArrayBuffer>;
  error?: string;
  fatal?: string;
  memory?: number;
}
interface Pending {
  message: Message;
  resolve: (reply: Reply) => void;
  reject: (error: Error) => void;
}

const pending = new Map<number, Pending>();
const files = new Map<string, File>();
let output: { id: string; blob: Blob; url: string } | null = null;
let worker: Worker | null = null;
let nextId = 0;

function start(): Worker {
  const w = new Worker("./worker.js");
  w.onmessage = ({ data }: MessageEvent<Reply>) => {
    if (data.fatal) {
      restart([...pending.keys()], new ApiError(data.fatal));
      return;
    }
    const call = pending.get(data.id ?? -1);
    if (!call) return;
    pending.delete(call.message.id);
    if (data.error) call.reject(new ApiError(data.error));
    else call.resolve(data);
    if (pending.size === 0 && (data.memory ?? 0) > ENGINE_MEMORY_LIMIT) {
      w.terminate();
      worker = null; // the next call starts a fresh one
    }
  };
  w.onerror = (event) => restart([...pending.keys()], new ApiError(event.message || "the engine worker failed"));
  return w;
}

/** A running bake can only be stopped by ending its worker; other calls are sent again. */
function restart(failed: number[], error: Error): void {
  worker?.terminate();
  worker = null;
  for (const id of failed) {
    pending.get(id)?.reject(error);
    pending.delete(id);
  }
  if (pending.size === 0) return;
  worker = start();
  for (const call of pending.values()) worker.postMessage(call.message);
}

function send(message: Omit<Message, "id">, signal?: AbortSignal): Promise<Reply> {
  const id = ++nextId;
  return new Promise<Reply>((resolve, reject) => {
    const abort = () => {
      if (pending.has(id)) restart([id], new DOMException("aborted", "AbortError"));
    };
    const timer = message.type === "bake"
      ? setTimeout(() => restart([id], new ApiError("bake stopped after 60 seconds")), BAKE_TIMEOUT_MS)
      : undefined;
    const done = () => {
      clearTimeout(timer);
      signal?.removeEventListener("abort", abort);
    };
    const call: Pending = {
      message: { ...message, id },
      resolve: (reply) => { done(); resolve(reply); },
      reject: (error) => { done(); reject(error); },
    };
    signal?.addEventListener("abort", abort);
    pending.set(id, call);
    worker ??= start();
    worker.postMessage(call.message);
  });
}

export async function fetchMeta(): Promise<Meta> {
  const reply = await send({ type: "meta" });
  return JSON.parse(reply.response ?? "") as Meta;
}

export async function postBake(request: BakeRequest, signal?: AbortSignal): Promise<BakeResponse> {
  const file = request.source.kind === "file" ? files.get(request.source.id) : undefined;
  if (request.source.kind === "file" && !file) throw new ApiError("the loaded file is no longer available");
  const reply = await send({ type: "bake", request: JSON.stringify(request), file }, signal);
  const response = JSON.parse(reply.response ?? "") as Omit<BakeResponse, "outputId">;
  // Only the latest output is kept, so memory does not grow with every bake.
  if (output) URL.revokeObjectURL(output.url);
  const blob = new Blob(reply.output ? [reply.output] : [], { type: "application/octet-stream" });
  output = { id: String(++nextId), blob, url: URL.createObjectURL(blob) };
  return { ...response, outputId: output.id };
}

export async function uploadFile(file: File): Promise<UploadInfo> {
  const id = String(++nextId);
  files.set(id, file);
  return { id, size: file.size, name: file.name };
}

export async function deleteUpload(id: string): Promise<void> {
  files.delete(id);
}

export function outputUrl(id: string): string {
  return output?.id === id ? output.url : "#";
}

export async function fetchOutputBlob(id: string): Promise<Blob> {
  if (output?.id !== id) throw new ApiError("the output is no longer available");
  return output.blob;
}

export function messageOf(error: unknown): string {
  if (error instanceof Error) return error.message;
  return String(error);
}
