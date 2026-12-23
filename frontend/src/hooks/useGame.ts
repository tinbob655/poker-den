import {useState, useEffect} from 'react';
import type GameState from "../types/state";
import type {Turn} from "../types/turn";
import api from "../axios.ts";
import type {AxiosResponse} from "axios";
import parseAxiosError from "../functions/parseAxiosError.ts";

interface UseGameExports {
    state: GameState;
    loading: boolean;
    error: string | null;

    makeTurn(turn: Turn): Promise<void>;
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
    const [loading, setLoading] = useState<boolean>(true);
    const [error, setError] = useState<string | null>(null);

    useEffect(() => {
        api.get("/state")
            .then((res: AxiosResponse<GameState>) => setState(res.data))
            .catch(err => setError(parseAxiosError(err).message))
            .finally(() => setLoading(false));
    }, []);

    async function makeTurn(turn: Turn): Promise<void> {
        await api.post("/move", turn);
    }

    return {
        state,
        loading,
        error,
        makeTurn,
    }
}