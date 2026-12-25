import React from 'react';
import type GameState from "../../types/state";
import PlayingCard from "../card/PlayingCard.tsx";
import Seat from "./Seat.tsx";
import './table.scss';

export default function Table({state}: { state: GameState }): React.ReactElement {
    const {players, draw, turnIndex, smallBlindIndex, bigBlindIndex, handOver} = state;
    const pot = players.reduce((sum, p) => sum + p.totalBet, 0);

    return (
        <div id="table">
            <div className="room">
                <div className="felt">
                    <div className="centre">
                        <span className="pot">Pot <strong>{pot.toLocaleString()}</strong></span>
                        <div className="board">
                            {draw.map((card, i) =>
                                <PlayingCard key={`${i}${card?.suit}${card?.rank}`} card={card}/>)}
                        </div>
                    </div>
                </div>

                {players.map((player, i) => {
                    // player 0 (you) sits at the bottom, everyone else is spread clockwise
                    const angle = Math.PI / 2 + (i * 2 * Math.PI) / players.length;
                    return <Seat key={i}
                                 player={player}
                                 x={50 + 44 * Math.cos(angle)}
                                 y={50 + 40 * Math.sin(angle)}
                                 active={!handOver && i === turnIndex}
                                 blind={i === smallBlindIndex ? 'SB' : i === bigBlindIndex ? 'BB' : null}/>;
                })}
            </div>
        </div>
    );
}
