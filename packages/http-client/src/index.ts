export interface RequestOptions {
  signal?: AbortSignal;
  timeoutMs?: number;
}

interface Message {
  method: "GET" | "POST" | "PUT" | "PATCH" | "DELETE";
  url: string;
  body?: unknown;
  upload?: true;
  download?: true;
}

export type Transport = <T>(message: Message, options?: RequestOptions) => Promise<T>;

export class ApiError extends Error {
  readonly status: number;
  readonly requestId: string;

  constructor(status: number, code: string, requestId = "") {
    super(code);
    this.name = "ApiError";
    this.status = status;
    this.requestId = requestId;
  }
}

// A client belongs to exactly one application. No account state, tokens,
// redirect decisions or automatic retries are shared across apps.
export function httpClient(timeoutMs = 15_000): Transport {
  return async <T>(message: Message, options: RequestOptions = {}): Promise<T> => {
    const binary = "application/octet-stream";
    const headers = new Headers({ Accept: message.download ? binary : "application/json" });
    if (!message.url.startsWith("/api/")) throw new Error("Invalid API URL");
    if (message.upload && !(message.body instanceof Blob)) throw new Error("Expected upload bytes");
    if (message.body !== undefined) headers.set("Content-Type", message.upload ? binary : "application/json");
    const deadline = AbortSignal.timeout(options.timeoutMs ?? timeoutMs);
    const signal = options.signal ? AbortSignal.any([deadline, options.signal]) : deadline;
    try {
      const response = await fetch(message.url, {
        method: message.method, credentials: "same-origin", mode: "same-origin",
        headers, signal, redirect: "error", cache: "no-store",
        body: message.upload ? message.body as Blob : message.body !== undefined ? JSON.stringify(message.body) : undefined,
      });
      const requestId = response.headers.get("X-Request-ID") ?? "";
      if (message.download && response.ok) {
        if (response.headers.get("Content-Type") !== binary) throw new ApiError(502, "invalid_file", requestId);
        return await response.blob() as T;
      }
      if (response.status === 204) return undefined as T;
      const value = await response.json().catch(() => undefined);
      if (!response.ok) throw new ApiError(response.status, value?.code ?? "request_failed", requestId);
      if (value === undefined || value === null) throw new ApiError(502, "invalid_response", requestId);
      return value as T;
    } catch (err) {
      if (err instanceof ApiError || options.signal?.aborted) throw err;
      throw new ApiError(0, deadline.aborted ? "timeout" : "network_error");
    }
  };
}

// Client command IDs are UUIDs in the typed body. Some loopback and local
// development contexts only expose getRandomValues.
export function commandId(): string {
  if (typeof crypto.randomUUID === "function") return crypto.randomUUID();
  const bytes = crypto.getRandomValues(new Uint8Array(16));
  bytes[6] = (bytes[6] & 15) | 64;
  bytes[8] = (bytes[8] & 63) | 128;
  const hex = Array.from(bytes, b => b.toString(16).padStart(2, "0")).join("");
  return [hex.slice(0, 8), hex.slice(8, 12), hex.slice(12, 16), hex.slice(16, 20), hex.slice(20)].join("-");
}

// Call once per user action. Start a fresh action after confirmation.
export function commandFor() {
  let previous = "";
  let id = "";
  return <T extends object>(value: T) => {
    const fingerprint = JSON.stringify(value);
    if (previous !== fingerprint) {
      id = commandId();
      previous = fingerprint;
    }
    return { ...value, commandId: id };
  };
}
