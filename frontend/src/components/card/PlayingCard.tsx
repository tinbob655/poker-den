import React from 'react';
import type {OpCard, Suit} from "../../types/model";
import './playingCard.scss';

//`\uFE0E` stops phones drawing the suits as emojis
const SUITS: Record<Suit, string> = {SPADES: '♠\uFE0E', HEARTS: '♥\uFE0E', DIAMONDS: '♦\uFE0E', CLUBS: '♣\uFE0E'};
const FACES: Record<number, string> = {11: 'J', 12: 'Q', 13: 'K', 14: 'A'};

export default function PlayingCard({card}: { card: OpCard }): React.ReactElement {
    if (!card) return <div className="playingCard empty" aria-label="No card yet"/>;

    //the backend sends hidden cards as empty. No information = face down
    if (!card.suit) return <div className="playingCard back" aria-label="Hidden card"/>;

    const rank = FACES[card.rank] ?? card.rank;
    const red = card.suit === 'HEARTS' || card.suit === 'DIAMONDS';

    return (
        <div className={`playingCard face ${red ? 'red' : ''}`} role="img"
             aria-label={`${rank} of ${card.suit.toLowerCase()}`}>
            <span className="corner">{rank}<br/>{SUITS[card.suit]}</span>
            <span className="pip">{SUITS[card.suit]}</span>
        </div>
    );
}
