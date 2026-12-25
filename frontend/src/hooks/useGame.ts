import {useState, useEffect, useRef} from 'react';
import type GameState from "../types/state";
import type {Turn} from "../types/turn";
import type {ClientMessage, ServerMessage} from "../types/messages";

interface UseGameExports {
    state: GameState;
    handDescription: string;
    started: boolean;
    loading: boolean;
    error: string | null;

    startGame(players: number): void;
    makeTurn(turn: Turn): void;
    nextHand(): void;
}

const defaultState: GameState = {
    players: [],
    turnIndex: -1,
    bigBlindIndex: -1,
    smallBlindIndex: -1,
    deck: [],
    draw: [null, null, null, null, null],
    currentBet: 0,
    handOver: false,
    gameOver: false,
    result: '',
}

export default function useGame(): UseGameExports {

    const [state, setState] = useState<GameState>(defaultState);
    const [handDescription, setHandDescription] = useState<string>('');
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

        //handles all messages coming from the server
        socket.onmessage = (event) => {
            const msg = JSON.parse(event.data) as ServerMessage;
            waiting.current = false;

            switch (msg.type) {
                case 'STATE':
                    setState(msg.state);
                    setHandDescription(msg.handDescription);
                    setStarted(true);
                    setError(null);
                    break;
                case 'ERROR':
                    setError(msg.error);
                    break;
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

    function send(message: ClientMessage): void {
        const socket = socketRef.current;
        if (socket?.readyState !== WebSocket.OPEN) throw new Error("Socket was not open to send message: " + message.type)
        socket.send(JSON.stringify(message));
    }

    function startGame(players: number): void {
        send({type: 'START', players});
        setLoading(true);
    }

    function makeTurn(turn: Turn): void {
        if (waiting.current || state.turnIndex !== 0) return;
        send({type: 'TURN', turn});
        waiting.current = true;
    }

    function nextHand(): void {
        send({type: 'NEXT'});
    }

    return {state, handDescription, started, loading, error, startGame, makeTurn, nextHand};
}
