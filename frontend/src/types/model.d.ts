import type {Rank} from './rank.ts';

//cards
export type Suit = 'DIAMONDS' | 'HEARTS' | 'SPADES' | 'CLUBS';
export interface Card {
    rank: Rank;
    suit: Suit;
}
export type OpCard = null | Card;