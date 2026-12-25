import type {Card, OpCard} from "./model";

export default interface GameState {
    players: Player[];

    turnIndex: number;
    bigBlindIndex: number;
    smallBlindIndex: number;

    deck: Card[];
    draw: [OpCard, OpCard, OpCard, OpCard, OpCard];

    handOver: boolean;
}

export interface Player {
    readonly name: string;
    hand: [Card, Card];
    bank: number;
    bet: number;
    folded: boolean;
}