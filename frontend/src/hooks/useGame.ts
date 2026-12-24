import {useState, useEffect, useRef} from 'react';
import type GameState from "../types/state";
import type {Turn} from "../types/turn";
import type {StartGameRequest} from "../DTO/startGame";
import api from "../axios.ts";
import parseAxiosError from "../functions/parseAxiosError.ts";
import type {AxiosResponse} from "axios";

interface UseGameExports {
    state: GameState;
    started: boolean;
    loading: boolean;
    error: string | null;

    startGame(request: StartGameRequest): Promise<void>;
    makeTurn(turn: Turn): void;
    describeHand(): Promise<string>;
}

const defaultState: GameState = {
    players: [],
    turnIndex: -1,
    bigBlindIndex: -1,
    smallBlindIndex: -1,
    deck: [],
    draw: [null, null, null, null, null],
}

export default function useGame(): UseGameExports {

    const [state, setState] = useState<GameState>(defaultState);
    const [started, setStarted] = useState<boolean>(false);
    const [loading, setLoading] = useState<boolean>(true);
    const [error, setError] = useState<string | null>(null);
    const socketRef = useRef<WebSocket | null>(null);
    const waiting = useRef(false);

    useEffect(() => {

        const url = `${import.meta.env.VITE_API_BASE_URL.replace(/^http/, 'ws')}/ws`;
        const socket = new WebSocket(url);
        socketRef.current = socket;

        socket.onopen = () => setLoading(false);
        socket.onmessage = (event) => {
            const msg = JSON.parse(event.data) as GameState | { error: string };
            waiting.current = false;
            if ('error' in msg) {
                setError(msg.error);
            }
            else {
                setState(msg);
                setStarted(true);
                setError(null);
            }
            setLoading(false);
        };
        socket.onclose = () => {
            setError("Connection lost. Refresh the page.");
            setLoading(true);
        };

        return () => {
            socket.onopen = socket.onmessage = socket.onclose = null;
            socket.close();
        };
    }, []);

    async function startGame(request: StartGameRequest): Promise<void> {
        setLoading(true);
        try {
            await api.post("/start", request);
        }
        catch (err) {
            setError(parseAxiosError(err).message);
            setLoading(false);
        }
    }

    function makeTurn(turn: Turn): void {
        const socket = socketRef.current;
        if (socket?.readyState !== WebSocket.OPEN || waiting.current || state.turnIndex !== 0) return;
        waiting.current = true;
        socket.send(JSON.stringify(turn));
    }

    async function describeHand(): Promise<string> {
        const res: AxiosResponse<string> = await api.get("/describeHand");
        return res.data;
    }

    return {state, started, loading, error, startGame, makeTurn, describeHand};
}