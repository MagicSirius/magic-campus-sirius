import { SiriusGatewayClient, type GatewayClientOptions } from "./gateway-client";

export interface PortalSession {
  username: string;
  gameToken: string;
  expiresAt?: string;
}

export interface BrowserGameOptions extends Omit<GatewayClientOptions, "gameToken"> {
  accessToken: string;
  validationEndpoint?: string;
}

export interface BrowserGameSession {
  username: string;
  expiresAt?: string;
  gateway: SiriusGatewayClient;
}

/**
 * Exchanges the permanent portal link for a short-lived game session.
 * The permanent access token is sent only to the same-origin portal validation
 * endpoint; only the temporary gameToken is passed to the WebSocket gateway.
 */
export async function createBrowserGameSession(
  options: BrowserGameOptions,
): Promise<BrowserGameSession> {
  if (!/^[a-f0-9]{64}$/i.test(options.accessToken)) {
    throw new Error("Link de acesso inválido. Gere um novo link no portal.");
  }

  const endpoint = options.validationEndpoint ?? "/api/session/validate";
  const url = new URL(endpoint, window.location.origin);
  url.searchParams.set("token", options.accessToken);

  const response = await fetch(url.toString(), {
    method: "GET",
    credentials: "same-origin",
    cache: "no-store",
    headers: { Accept: "application/json" },
  });

  const body = (await response.json()) as Partial<PortalSession> & {
    ok?: boolean;
    message?: string;
  };

  if (!response.ok || body.ok !== true || !body.username || !body.gameToken) {
    throw new Error(body.message || "Não foi possível validar o acesso ao jogo.");
  }

  const gateway = new SiriusGatewayClient({
    url: options.url,
    gameToken: body.gameToken,
    WebSocketImpl: options.WebSocketImpl,
    requestTimeoutMs: options.requestTimeoutMs,
    onCallback: options.onCallback,
    onStatus: options.onStatus,
  });

  try {
    await gateway.connect();
  } catch (error) {
    gateway.close();
    throw error;
  }

  return {
    username: body.username,
    expiresAt: body.expiresAt,
    gateway,
  };
}

/** Reads the legacy portal link parameter without retaining it in storage. */
export function readPortalAccessToken(search: string = window.location.search): string {
  return new URLSearchParams(search).get("user") ?? "";
}
