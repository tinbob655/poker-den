import React from 'react';
import type GameState from "../../types/state";
import type {Player} from "../../types/state";
import PlayingCard from "../card/PlayingCard.tsx";
import './handOverview.scss';

//should calculate and describe the best hand the player has. eg "pair of kings"
function describeHand(_hand: Player['hand'], _draw: GameState['draw']): string | void {
    //TODO: MOVE THIS TO BACKEND & IMPLEMENT
}

export default function HandOverview({player, draw}: { player: Player; draw: GameState['draw'] }): React.ReactElement {
    const handName = describeHand(player.hand, draw) || 'Your hand';

    return (
        <section className="handOverview" aria-label="Your hand">
            <div className="fan">
                {player.hand.map((card, i) => <PlayingCard key={`${i}${card.suit}${card.rank}`} card={card}/>)}
            </div>
            <div>
                <h2>{handName}</h2>
                <dl>
                    <dt>Stack</dt>
                    <dd>{player.bank.toLocaleString()}</dd>
                    <dt>In the pot</dt>
                    <dd>{player.bet.toLocaleString()}</dd>
                </dl>
            </div>
        </section>
    );
}
