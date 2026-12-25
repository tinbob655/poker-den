import React from 'react';
import type {Player} from "../../types/state";
import PlayingCard from "../card/PlayingCard.tsx";
import './handOverview.scss';

export default function HandOverview({player, handName}: { player: Player; handName: string }): React.ReactElement {
    return (
        <section className="handOverview" aria-label="Your hand">
            <div className="fan">
                {player.hand.map((card, i) => <PlayingCard key={`${i}${card.suit}${card.rank}`} card={card}/>)}
            </div>
            <div>
                <h2>{handName || 'Your hand'}</h2>
                <dl>
                    <dt>Stack</dt>
                    <dd>{player.bank.toLocaleString()}</dd>
                    <dt>In the pot</dt>
                    <dd>{player.totalBet.toLocaleString()}</dd>
                </dl>
            </div>
        </section>
    );
}
