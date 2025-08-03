export namespace main {
	
	export class PiecePosition {
	    row: number;
	    col: number;
	    piece: string;
	
	    static createFrom(source: any = {}) {
	        return new PiecePosition(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.row = source["row"];
	        this.col = source["col"];
	        this.piece = source["piece"];
	    }
	}
	export class Move {
	    positions: PiecePosition[];
	    captures: PiecePosition[];
	
	    static createFrom(source: any = {}) {
	        return new Move(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.positions = this.convertValues(source["positions"], PiecePosition);
	        this.captures = this.convertValues(source["captures"], PiecePosition);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class Problem {
	    boards: string[][][];
	    moves: Move[];
	    possibleMoves: Record<string, Move[]>;
	
	    static createFrom(source: any = {}) {
	        return new Problem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.boards = source["boards"];
	        this.moves = this.convertValues(source["moves"], Move);
	        this.possibleMoves = this.convertValues(source["possibleMoves"], Move[], true);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ProblemWithSolution {
	    name: string;
	    position: string;
	    solution: string;
	
	    static createFrom(source: any = {}) {
	        return new ProblemWithSolution(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.position = source["position"];
	        this.solution = source["solution"];
	    }
	}

}

