import type { LogicalConnection } from "../network/gateway-client";
import type { CharacterLobbyOptions, CharacterLobbyState, LobbyCharacter } from "../lobby/character-lobby";
import { SiriusCharacterLobby } from "../lobby/character-lobby";

export type WorldEntryStatus = "idle" | "loading-characters" | "ready" | "selecting" | "loading-scene" | "in-world" | "error" | "closed";

export interface WorldEntryState {
  status: WorldEntryStatus;
  username: string;
  characters: LobbyCharacter[];
  selectedCharacterId?: string;
  playerData?: Record<string, unknown>;
  mapId?: number;
  error?: string;
}

export interface WorldEntryOptions extends CharacterLobbyOptions {
  onWorldState?: (state: WorldEntryState) => void;
  onWorldCallback?: (connection: LogicalConnection, method: string, args: unknown[]) => void;
}

/**
 * Coordinates the server's existing post-selection sequence.
 * It does not render the map; it only confirms that the server has emitted
 * the player and initial world-object callbacks.
 */
export class SiriusWorldEntry {
  private readonly lobby: SiriusCharacterLobby;
  private readonly options: WorldEntryOptions;
  private state: WorldEntryState = { status: "idle", username: "", characters: [] };
  private unsubscribe?: () => void;
  private resolvePlayer?: (data: Record<string, unknown>) => void;
  private rejectPlayer?: (error: Error) => void;
  private playerTimer?: ReturnType<typeof setTimeout>;
  private sceneCallbacks = new Set<string>();

  constructor(options: WorldEntryOptions) {
    this.options = options;
    this.lobby = new SiriusCharacterLobby({
      ...options,
      onGameCallback: (connection, method, args) => {
        this.handleCallback(connection, method, args);
        options.onGameCallback?.(connection, method, args);
      },
    });
    this.unsubscribe = this.lobby.subscribe((state) => this.handleLobbyState(state));
  }

  getState(): WorldEntryState {
    return { ...this.state, characters: [...this.state.characters] };
  }

  async connect(): Promise<LobbyCharacter[]> {
    this.update({ status: "loading-characters", error: undefined });
    try {
      return await this.lobby.connect();
    } catch (error) {
      this.update({ status: "error", error: error instanceof Error ? error.message : "Falha no lobby." });
      throw error;
    }
  }

  async enter(characterId: number | string): Promise<void> {
    const id = Number(characterId);
    if (!Number.isSafeInteger(id) || id <= 0) throw new Error("ID de personagem inválido.");
    this.update({ status: "selecting", selectedCharacterId: String(id), error: undefined });
    this.sceneCallbacks.clear();

    const player = new Promise<Record<string, unknown>>((resolve, reject) => {
      this.resolvePlayer = resolve;
      this.rejectPlayer = reject;
      this.playerTimer = setTimeout(() => this.rejectPlayerData(
        new Error("O servidor não enviou onChooseCharactor após a seleção.")
      ), this.options.requestTimeoutMs ?? 15000);
    });

    try {
      await this.lobby.selectCharacter(id);
      const playerData = await player;
      const mapId = Number(playerData.posMapId ?? playerData.mapId);
      if (!Number.isSafeInteger(mapId) || mapId <= 0) {
        throw new Error("O payload onChooseCharactor não contém um mapa válido.");
      }
      this.update({ status: "loading-scene", playerData, mapId });

      // SceneLogin derives the authoritative map from the authenticated character.
      await this.lobby["session"].gateway.rpc("scene", "sceneLogin", []);
      await Promise.all([
        this.lobby["session"].gateway.rpc("scene", "createNpcs", []),
        this.lobby["session"].gateway.rpc("scene", "createBoss", []),
        this.lobby["session"].gateway.rpc("scene", "createChars", []),
      ]);
      const required = ["onSceneLogin", "onCreateCharactor", "onCreateNpcs", "onCreateBoss", "onCreateChars"];
      const missing = required.filter((method) => !this.sceneCallbacks.has(method));
      if (missing.length) {
        throw new Error("Inicialização incompleta do mapa. Callbacks ausentes: " + missing.join(", "));
      }
      this.update({ status: "in-world" });
    } catch (error) {
      const message = error instanceof Error ? error.message : "Não foi possível entrar no mapa.";
      this.update({ status: "error", error: message });
      throw new Error(message);
    } finally {
      this.clearPlayerWait();
    }
  }

  close(): void {
    this.clearPlayerWait();
    this.unsubscribe?.();
    this.lobby.close();
    this.update({ status: "closed" });
  }

  private handleLobbyState(state: CharacterLobbyState): void {
    this.update({
      username: state.username,
      characters: state.characters,
      selectedCharacterId: state.selectedCharacterId,
      ...(state.status === "error" ? { status: "error" as const, error: state.error } : {}),
      ...(state.status === "closed" ? { status: "closed" as const } : {}),
      ...(state.status === "ready" && this.state.status !== "loading-scene" && this.state.status !== "in-world"
        ? { status: "ready" as const } : {}),
    });
  }

  private handleCallback(connection: LogicalConnection, method: string, args: unknown[]): void {
    if (connection !== "scene") return;
    if (method === "onChooseCharactor") {
      const payload = args[0];
      const data = payload && typeof payload === "object"
        ? (payload as Record<string, unknown>).cData as Record<string, unknown> | undefined
        : undefined;
      if (!data) {
        this.rejectPlayerData(new Error("Payload onChooseCharactor sem cData."));
      } else {
        this.resolvePlayer?.(data);
        this.resolvePlayer = undefined;
        this.rejectPlayer = undefined;
      }
    }
    if (["onSceneLogin", "onCreateCharactor", "onCreateNpcs", "onCreateBoss", "onCreateChars"].includes(method)) {
      this.sceneCallbacks.add(method);
    }
    this.options.onWorldCallback?.(connection, method, args);
  }

  private rejectPlayerData(error: Error): void {
    this.rejectPlayer?.(error);
    this.resolvePlayer = undefined;
    this.rejectPlayer = undefined;
  }

  private clearPlayerWait(): void {
    if (this.playerTimer) clearTimeout(this.playerTimer);
    this.playerTimer = undefined;
    this.rejectPlayer = undefined;
    this.resolvePlayer = undefined;
  }

  private update(patch: Partial<WorldEntryState>): void {
    this.state = { ...this.state, ...patch };
    this.options.onWorldState?.(this.getState());
  }
}
