import type GameState from "./state";
import type {Turn} from "./turn";

export type ClientMessage =
    | { type: 'START'; players: number }
    | { type: 'TURN'; turn: Turn }
    | { type: 'NEXT' };

export type ServerMessage =
    | { type: 'STATE'; state: GameState; handDescription: string }
    | { type: 'ERROR'; error: string };