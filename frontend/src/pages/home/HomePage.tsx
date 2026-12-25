import React, {useState} from 'react';
import PageHeader from "../../components/pageHeader/PageHeader.tsx";
import Table from "../../components/table/Table.tsx";
import HandOverview from "../../components/handOverview/HandOverview.tsx";
import ActionBar from "../../components/actionBar/ActionBar.tsx";
import useGame from "../../hooks/useGame.ts";
import './homePage.scss';


export default function HomePage(): React.ReactElement {
    const {state, handDescription, started, loading, error, startGame, makeTurn, nextHand} = useGame();
    const [opponents, setOpponents] = useState<number>(3);
    const me = state.players[0];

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

    //what goes under your hand once it is finished
    function handResult(): React.ReactElement {
        return (
            <div className="actionBar">
                <p className="turnNote" role="status">{state.result}</p>
                {state.gameOver
                    ? <>
                        <p className="turnNote">{me.bank > 0 ? 'You won the game!' : 'You are out of chips.'}</p>
                        <button className="raise" onClick={() => window.location.reload()}>Play again</button>
                    </>
                    : <button className="raise" onClick={nextHand}>Next hand</button>}
            </div>
        );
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
                        {state.handOver
                            ? handResult()
                            : <ActionBar owed={state.currentBet - me.bet}
                                         bank={me.bank}
                                         canAct={state.turnIndex === 0 && !me.folded && me.bank > 0 && !loading}
                                         onFold={handleFold}
                                         onCheck={handleCheck}
                                         onMatch={handleMatch}
                                         onRaise={handleRaise}/>}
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
