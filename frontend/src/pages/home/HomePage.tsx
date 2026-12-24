import React, {useState} from 'react';
import PageHeader from "../../components/pageHeader/PageHeader.tsx";
import Table from "../../components/table/Table.tsx";
import HandOverview from "../../components/handOverview/HandOverview.tsx";
import ActionBar from "../../components/actionBar/ActionBar.tsx";
import useGame from "../../hooks/useGame.ts";
import './homePage.scss';


export default function HomePage(): React.ReactElement {
    const {state, handDescription, started, loading, error, startGame, makeTurn} = useGame();
    const [opponents, setOpponents] = useState<number>(3);
    const me = state.players[0];
    const highestBet = Math.max(0, ...state.players.map(p => p.bet));

    function handleStart(opponents: number): void {
        startGame(opponents + 1);
    }

    function handleFold(): void {
        makeTurn({moveType: "FOLD"});
    }

    function handleCheck(): void {
        makeTurn({moveType: "CHECK"});
    }

    function handleMatch(): void {
        makeTurn({moveType: "MATCH"});
    }

    function handleRaise(amount: number): void {
        makeTurn({moveType: "RAISE", moveData: {raiseAmount: amount}});
    }

    return (
        <div className="page homePage">
            <PageHeader title="Welcome to the Poker Den!" subtitle="Try your best to beat the bot"/>

            {error && <p className="error" role="alert">{error}</p>}

            {started && me ? (
                <div className="gameArea">
                    <Table state={state}/>
                    <aside className="sidebar">
                        <HandOverview player={me} handName={handDescription}/>
                        <ActionBar owed={highestBet - me.bet}
                                   bank={me.bank}
                                   canAct={state.turnIndex === 0 && !me.folded && !loading}
                                   onFold={handleFold}
                                   onCheck={handleCheck}
                                   onMatch={handleMatch}
                                   onRaise={handleRaise}/>
                    </aside>
                </div>
            ) : (
                <div className="lobby">
                    <h2>Pull up a chair</h2>
                    <label>
                        Bots at the table: <strong>{opponents}</strong>
                        <input type="range" min={1} max={5} value={opponents}
                               onChange={e => setOpponents(Number(e.target.value))}/>
                    </label>
                    <button disabled={loading} onClick={() => handleStart(opponents)}>
                        {loading ? 'Connecting…' : 'Deal me in'}
                    </button>
                </div>
            )}
        </div>
    );
}