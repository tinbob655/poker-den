import React, {useState} from 'react';
import './actionBar.scss';

interface ActionBarProps {
    owed: number;
    bank: number;
    canAct: boolean;
    onFold(): void;
    onCheck(): void;
    onMatch(): void;
    onRaise(amount: number): void;
}

export default function ActionBar(props: ActionBarProps): React.ReactElement {
    const {owed, bank, canAct, onFold, onCheck, onMatch, onRaise} = props;
    const [amount, setAmount] = useState<number>(0);

    //a raise has to put in more than it takes to call
    const min = Math.max(owed, 0) + 1;
    const raise = Math.min(Math.max(amount, min), bank);
    const canRaise = canAct && bank >= min;

    return (
        <div className="actionBar">
            <p className="turnNote" aria-live="polite">{canAct ? 'Your move' : 'Waiting for your turn'}</p>

            <div className="buttons">
                <button className="fold" disabled={!canAct} onClick={onFold}>Fold</button>
                {owed > 0
                    ? <button disabled={!canAct} onClick={onMatch}>
                        {owed >= bank ? `All in ${bank.toLocaleString()}` : `Call ${owed.toLocaleString()}`}
                    </button>
                    : <button disabled={!canAct || owed !== 0} onClick={onCheck}>Check</button>}
                <button className="raise" disabled={!canRaise} onClick={() => onRaise(raise)}>
                    {canRaise ? `Raise ${raise.toLocaleString()}` : 'Raise'}
                </button>
            </div>

            <input type="range" aria-label="Raise amount" disabled={!canRaise}
                   min={min} max={Math.max(bank, min)} value={raise}
                   onChange={e => setAmount(Number(e.target.value))}/>
        </div>
    );
}
