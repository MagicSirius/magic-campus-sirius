export type LogicalConnection = "global" | "scene";

export interface GatewayEnvelope<T = unknown> {
  version: 1;
  type: "callback" | "rpc.result" | "rpc.error" | "error" | "status";
  connection?: LogicalConnection;
  requestId?: string;
  transactionId?: number;
  method?: string;
  payload?: T;
  error?: string;
}

export interface GatewayClientOptions {
  url: string;
  gameToken: string;
  WebSocketImpl?: typeof WebSocket;
  requestTimeoutMs?: number;
  onCallback?: (connection: LogicalConnection, method: string, args: unknown[]) => void;
  onStatus?: (status: "connecting" | "open" | "authenticated" | "closed" | "error", detail?: string) => void;
}

interface PendingRequest {
  connection: LogicalConnection;
  resolve: (value: unknown) => void;
  reject: (error: Error) => void;
  timeout: ReturnType<typeof setTimeout>;
}

/**
 * Browser-native client for the Sirius JSON/WebSocket v1 gateway.
 * It intentionally does not emulate RTMP/AMF0; it speaks the separate browser protocol.
 */
export class SiriusGatewayClient {
  private socket?: WebSocket;
  private readonly pending = new Map<string, PendingRequest>();
  private readonly WebSocketImpl: typeof WebSocket;
  private readonly timeoutMs: number;
  private requestSequence = 0;
  private authenticated = false;

  constructor(private readonly options: GatewayClientOptions) {
    this.WebSocketImpl = options.WebSocketImpl ?? WebSocket;
    this.timeoutMs = options.requestTimeoutMs ?? 15000;
    if (!options.url.startsWith("wss://") && !options.url.startsWith("ws://")) {
      throw new Error("Gateway URL must use ws:// or wss://");
    }
    if (!options.gameToken) throw new Error("A validated game token is required");
  }

  connect(): Promise<void> {
    if (this.socket && this.socket.readyState !== this.WebSocketImpl.CLOSED) {
      return Promise.reject(new Error("Gateway connection already exists"));
    }
    this.options.onStatus?.("connecting");
    return new Promise((resolve, reject) => {
      const socket = new this.WebSocketImpl(this.options.url);
      this.socket = socket;
      let settled = false;

      socket.onopen = () => {
        this.options.onStatus?.("open");
        socket.send(JSON.stringify({ version: 1, type: "auth", token: this.options.gameToken }));
      };
      socket.onmessage = (event: MessageEvent<string>) => {
        let message: GatewayEnvelope;
        try {
          message = JSON.parse(String(event.data)) as GatewayEnvelope;
        } catch {
          this.failConnection("Gateway returned invalid JSON");
          if (!settled) { settled = true; reject(new Error("Gateway returned invalid JSON")); }
          return;
        }
        if (message.version !== 1) {
          this.failConnection("Unsupported gateway protocol version");
          if (!settled) { settled = true; reject(new Error("Unsupported gateway protocol version")); }
          return;
        }
        if (message.type === "error" && !this.authenticated) {
          const error = new Error(message.error || "Authentication failed");
          this.options.onStatus?.("error", error.message);
          if (!settled) { settled = true; reject(error); }
          socket.close();
          return;
        }
        if (message.type === "callback" && message.method) {
          const role = message.connection;
          if (role === "global" || role === "scene") {
            this.options.onCallback?.(role, message.method, Array.isArray(message.payload) ? message.payload : [message.payload]);
            if (message.method === "onWebSocketReady" && !this.authenticated) {
              this.authenticated = true;
              this.options.onStatus?.("authenticated");
              if (!settled) { settled = true; resolve(); }
            }
          }
          return;
        }
        if (message.type === "rpc.result" || message.type === "rpc.error") {
          const pending = message.requestId ? this.pending.get(message.requestId) : undefined;
          if (!pending || !message.requestId) return;
          clearTimeout(pending.timeout);
          this.pending.delete(message.requestId);
          if (message.type === "rpc.error") pending.reject(new Error(message.error || "RPC failed"));
          else pending.resolve(message.payload);
          return;
        }
        if (message.type === "error") {
          this.options.onStatus?.("error", message.error);
        }
      };
      socket.onerror = () => {
        this.options.onStatus?.("error", "WebSocket transport error");
        if (!settled) { settled = true; reject(new Error("WebSocket transport error")); }
      };
      socket.onclose = () => {
        this.authenticated = false;
        this.rejectPending("Gateway connection closed");
        this.options.onStatus?.("closed");
        if (!settled) { settled = true; reject(new Error("Gateway closed before authentication")); }
      };
    });
  }

  rpc<T = unknown>(connection: LogicalConnection, method: string, args: unknown[] = []): Promise<T> {
    if (!this.authenticated || !this.socket || this.socket.readyState !== this.WebSocketImpl.OPEN) {
      return Promise.reject(new Error("Gateway is not authenticated"));
    }
    const requestId = this.nextRequestId();
    return new Promise<T>((resolve, reject) => {
      const timeout = setTimeout(() => {
        this.pending.delete(requestId);
        reject(new Error(`RPC timed out: ${method}`));
      }, this.timeoutMs);
      this.pending.set(requestId, { connection, resolve: resolve as (value: unknown) => void, reject, timeout });
      try {
        this.socket!.send(JSON.stringify({
          version: 1,
          type: "rpc",
          connection,
          requestId,
          transactionId: this.requestSequence,
          method,
          payload: args,
        }));
      } catch (error) {
        clearTimeout(timeout);
        this.pending.delete(requestId);
        reject(error instanceof Error ? error : new Error("Failed to send RPC"));
      }
    });
  }

  close(): void {
    this.authenticated = false;
    this.rejectPending("Gateway connection closed by client");
    this.socket?.close(1000, "client disconnect");
    this.socket = undefined;
  }

  private nextRequestId(): string {
    this.requestSequence += 1;
    return `sirius-${Date.now().toString(36)}-${this.requestSequence.toString(36)}`;
  }

  private rejectPending(message: string): void {
    for (const [id, pending] of this.pending) {
      clearTimeout(pending.timeout);
      pending.reject(new Error(message));
      this.pending.delete(id);
    }
  }

  private failConnection(message: string): void {
    this.options.onStatus?.("error", message);
    this.rejectPending(message);
    this.socket?.close(1002, "protocol error");
  }
}
