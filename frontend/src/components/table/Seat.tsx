import React from 'react';
import type {Player} from "../../types/state";
import PlayingCard from "../card/PlayingCard.tsx";

interface SeatProps {
    player: Player;
    x: number;
    y: number;
    active: boolean;
    blind: 'SB' | 'BB' | null;
}

export default function Seat({player, x, y, active, blind}: SeatProps): React.ReactElement {
    function status(): string {
        if (player.out) return 'Out';
        if (player.folded) return 'Folded';
        if (player.bank === 0) return 'All in';
        return player.bet > 0 ? `Bet ${player.bet.toLocaleString()}` : '\u00a0';
    }

    return (
        <div className={`seat ${active ? 'active' : ''} ${player.folded ? 'folded' : ''}`}
             style={{'--x': `${x}%`, '--y': `${y}%`} as React.CSSProperties}>
            <div className="hole">
                {!player.out && player.hand.map((card, i) =>
                    <PlayingCard key={`${i}${card.suit}${card.rank}`} card={card}/>)}
            </div>
            <div className="plate">
                <span className="name">{player.name}</span>
                <span className="bank">{player.bank.toLocaleString()}</span>
                {blind && <span className="blind" title={blind === 'SB' ? 'Small blind' : 'Big blind'}>{blind}</span>}
            </div>
            <span className="status">{status()}</span>
        </div>
    );
}
