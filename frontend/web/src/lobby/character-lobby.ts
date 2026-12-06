import type { LogicalConnection } from "./gateway-client";
import { createBrowserGameSession, type BrowserGameOptions, type BrowserGameSession } from "./portal-session";

export interface LobbyCharacter {
  id: number | string;
  name: string;
  level?: number;
  exp?: number;
  classId: number;
  gender?: number;
  delTime?: number;
  iconCode?: number;
  cl?: number;
  qn?: number;
}

export type LobbyStatus = "connecting" | "loading-characters" | "ready" | "selecting" | "entering-game" | "error" | "closed";

export interface CharacterLobbyState {
  status: LobbyStatus;
  username: string;
  characters: LobbyCharacter[];
  selectedCharacterId?: string;
  error?: string;
}

export interface CharacterLobbyOptions extends BrowserGameOptions {
  onState?: (state: CharacterLobbyState) => void;
  onGameCallback?: (connection: LogicalConnection, method: string, args: unknown[]) => void;
}

/**
 * Minimal lobby controller for the server's existing character contract:
 * scene callback onIcl(charList), then scene RPC chooseCharactor(characterID).
 * It deliberately leaves rendering and sceneLogin/game-world orchestration to
 * the next layer; selecting a character is not represented as map entry.
 */
export class SiriusCharacterLobby {
  private session?: BrowserGameSession;
  private state: CharacterLobbyState = {
    status: "connecting",
    username: "",
    characters: [],
  };
  private readonly listeners = new Set<(state: CharacterLobbyState) => void>();
  private resolveCharacters?: (characters: LobbyCharacter[]) => void;
  private rejectCharacters?: (error: Error) => void;
  private characterListTimer?: ReturnType<typeof setTimeout>;

  constructor(private readonly options: CharacterLobbyOptions) {}

  getState(): CharacterLobbyState {
    return { ...this.state, characters: [...this.state.characters] };
  }

  subscribe(listener: (state: CharacterLobbyState) => void): () => void {
    this.listeners.add(listener);
    listener(this.getState());
    return () => this.listeners.delete(listener);
  }

  async connect(): Promise<LobbyCharacter[]> {
    if (this.session) throw new Error("Lobby session is already connected");
    this.update({ status: "connecting", error: undefined });
    try {
      this.session = await createBrowserGameSession({
        ...this.options,
        onCallback: (connection, method, args) => {
          this.handleCallback(connection, method, args);
          this.options.onGameCallback?.(connection, method, args);
        },
        onStatus: (status, detail) => {
          if (status === "closed") {
            this.update({ status: "closed" });
          } else if (status === "error") {
            this.update({ status: "error", error: detail || "Falha na conexão." });
          }
          this.options.onStatus?.(status, detail);
        },
      });
      this.update({ username: this.session.username, status: "loading-characters" });
      return await new Promise<LobbyCharacter[]>((resolve, reject) => {
        this.resolveCharacters = resolve;
        this.rejectCharacters = reject;
        this.characterListTimer = setTimeout(() => {
          this.rejectCharacterList(new Error("O servidor não enviou a lista de personagens (onIcl)."));
        }, this.options.requestTimeoutMs ?? 15000);
      });
    } catch (error) {
      const message = error instanceof Error ? error.message : "Falha ao conectar ao jogo.";
      this.update({ status: "error", error: message });
      this.session?.gateway.close();
      this.session = undefined;
      throw error;
    }
  }

  rpc<T = unknown>(method: string, args: unknown[] = []): Promise<T> {
    if (!this.session) return Promise.reject(new Error("Lobby session is not connected."));
    return this.session.gateway.rpc<T>("scene", method, args);
  }

  async selectCharacter(characterId: number | string): Promise<void> {
    if (!this.session) throw new Error("Conecte ao lobby antes de selecionar um personagem.");
    const id = String(characterId);
    const selected = this.state.characters.find((character) => String(character.id) === id);
    if (!selected) throw new Error("Personagem não encontrado na lista recebida do servidor.");
    if (selected.delTime && selected.delTime > 0) throw new Error("Este personagem está em processo de exclusão.");
    this.update({ status: "selecting", selectedCharacterId: id, error: undefined });
    try {
      await this.session.gateway.rpc("scene", "chooseCharactor", [Number(id)]);
      this.update({ status: "entering-game" });
    } catch (error) {
      const message = error instanceof Error ? error.message : "Não foi possível selecionar o personagem.";
      this.update({ status: "ready", error: message });
      throw new Error(message);
    }
  }

  close(): void {
    if (this.characterListTimer) clearTimeout(this.characterListTimer);
    this.rejectCharacterList(new Error("Conexão encerrada."));
    this.session?.gateway.close();
    this.session = undefined;
    this.update({ status: "closed" });
  }

  private handleCallback(connection: LogicalConnection, method: string, args: unknown[]): void {
    if (connection !== "scene" || method !== "onIcl") return;
    const raw = args[0];
    if (!Array.isArray(raw)) {
      this.rejectCharacterList(new Error("O servidor enviou uma lista de personagens inválida."));
      return;
    }
    const characters = raw.filter((item): item is LobbyCharacter =>
      !!item && typeof item === "object" &&
      ("string" === typeof (item as LobbyCharacter).id || "number" === typeof (item as LobbyCharacter).id) &&
      typeof (item as LobbyCharacter).name === "string" &&
      typeof (item as LobbyCharacter).classId === "number",
    );
    if (characters.length !== raw.length) {
      this.rejectCharacterList(new Error("A lista contém personagens com campos incompatíveis."));
      return;
    }
    if (this.characterListTimer) clearTimeout(this.characterListTimer);
    this.resolveCharacters?.(characters);
    this.resolveCharacters = undefined;
    this.rejectCharacters = undefined;
    this.update({ status: "ready", characters });
  }

  private rejectCharacterList(error: Error): void {
    if (this.characterListTimer) clearTimeout(this.characterListTimer);
    this.rejectCharacters?.(error);
    this.resolveCharacters = undefined;
    this.rejectCharacters = undefined;
    if (this.state.status === "loading-characters") {
      this.update({ status: "error", error: error.message });
    }
  }

  private update(patch: Partial<CharacterLobbyState>): void {
    this.state = { ...this.state, ...patch };
    const snapshot = this.getState();
    this.options.onState?.(snapshot);
    for (const listener of this.listeners) listener(snapshot);
  }
}
