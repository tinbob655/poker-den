export type Turn =
    | { moveType: 'CHECK' }
    | { moveType: 'FOLD' }
    | { moveType: 'MATCH' }
    | { moveType: 'RAISE'; moveData: RaiseMove };

export interface RaiseMove {
    raiseAmount: number;
}