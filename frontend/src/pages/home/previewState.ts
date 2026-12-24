import type GameState from "../../types/state";
import type {Player} from "../../types/state";
import type {Card} from "../../types/model";

//NOTE: TEMPORARY FAKE DATA
const hidden = {rank: 0, suit: ''} as unknown as Card;
const opponent = (name: string, bank: number, bet: number, folded = false): Player =>
    ({name, bank, bet, folded, hand: [hidden, hidden]});

const previewState: GameState = {
    players: [
        {name: 'You', bank: 960, bet: 20, folded: false, hand: [{rank: 14, suit: 'SPADES'}, {rank: 13, suit: 'HEARTS'}]},
        opponent('Ace Bot', 940, 40),
        opponent('River Bot', 1000, 0, true),
        opponent('Bluff Bot', 960, 40),
    ],
    turnIndex: 0,
    smallBlindIndex: 2,
    bigBlindIndex: 3,
    deck: [],
    draw: [{rank: 13, suit: 'CLUBS'}, {rank: 7, suit: 'DIAMONDS'}, {rank: 2, suit: 'SPADES'}, null, null],
};

export default previewState;
