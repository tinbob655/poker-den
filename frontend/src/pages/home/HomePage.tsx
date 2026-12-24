import React, {useState} from 'react';
import PageHeader from "../../components/pageHeader/PageHeader.tsx";
import Table from "../../components/table/Table.tsx";
import HandOverview from "../../components/handOverview/HandOverview.tsx";
import ActionBar from "../../components/actionBar/ActionBar.tsx";
import useGame from "../../hooks/useGame.ts";
import previewState from "./previewState.ts";
import './homePage.scss';


const PREVIEW = false;

export default function HomePage(): React.ReactElement {
    const {state, handDescription, started, loading, error, startGame, makeTurn} = useGame();
    const [opponents, setOpponents] = useState<number>(3);

    const view = PREVIEW ? previewState : state;
    const inGame = PREVIEW || started;
    const me = view.players[0];
    const previous = view.players[view.players.length - 1];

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

            {error && !PREVIEW && <p className="error" role="alert">{error}</p>}

            {inGame && me ? (
                <div className="gameArea">
                    <Table state={view}/>
                    <aside className="sidebar">
                        <HandOverview player={me} handName={handDescription}/>
                        <ActionBar owed={previous.bet - me.bet}
                                   bank={me.bank}
                                   canAct={view.turnIndex === 0 && !me.folded && (PREVIEW || !loading)}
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