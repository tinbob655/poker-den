import type {Card, OpCard} from "./model";

export default interface GameState {
    players: Player[];

    turnIndex: number;
    bigBlindIndex: number;
    smallBlindIndex: number;

    deck: Card[];
    draw: [OpCard, OpCard, OpCard, OpCard, OpCard];

    currentBet: number;
    handOver: boolean;
    gameOver: boolean;
    result: string;
}

export interface Player {
    readonly name: string;
    hand: [Card, Card];
    bank: number;
    bet: number;
    totalBet: number;
    folded: boolean;
    out: boolean;
}