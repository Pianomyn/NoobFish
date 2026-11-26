package movement

import (
	"noobfish/board"
	"testing"
)

type enPassantTestCase struct {
	name            string
	whitePawn       board.Square
	blackPawn       board.Square
	enPassantSquare board.Square
	canEnPassant    bool
	sideToMove      board.Side
	expectedMoves   board.Bitboard
}

func buildChessBoardForEnPassant(context enPassantTestCase) *board.ChessBoard {
	sideToMove := context.sideToMove
	cb := &board.ChessBoard{
		SideToMove:      sideToMove,
		EnPassantSquare: board.NoSquare,
	}
	if context.canEnPassant {
		cb.EnPassantSquare = context.enPassantSquare
	}
	cb.Pieces[board.White][board.Pawn] = board.Bitboard(0).Set(context.whitePawn)
	cb.Pieces[board.Black][board.Pawn] = board.Bitboard(0).Set(context.blackPawn)
	cb.Colours[board.White] = cb.Pieces[board.White][board.Pawn]
	cb.Colours[board.Black] = cb.Pieces[board.Black][board.Pawn]
	cb.Occupied = cb.Colours[board.White] | cb.Colours[board.Black]

  for i := range cb.Mailbox {
		cb.Mailbox[i] = board.NoColouredPiece
	}

	cb.Mailbox[context.whitePawn] = board.WhitePawn
	cb.Mailbox[context.blackPawn] = board.BlackPawn
	return cb
}

func TestEnPassant(t *testing.T) {
	tests := []enPassantTestCase{
		{
			name:            "White - No en passant",
			whitePawn:       board.Square(board.B2),
			blackPawn:       board.Square(board.E5),
			enPassantSquare: board.NoSquare,
			canEnPassant:    false,
			sideToMove:      board.White,
			expectedMoves:   board.Bitboard(0).Set(board.B3).Set(board.B4),
		},
		{
			name:            "Black - No en passant",
			whitePawn:       board.Square(board.B2),
			blackPawn:       board.Square(board.E6),
			enPassantSquare: board.NoSquare,
			canEnPassant:    false,
			sideToMove:      board.Black,
			expectedMoves:   board.Bitboard(0).Set(board.E5),
		},
		{
			name:            "White - En Passant",
			whitePawn:       board.Square(board.B2),
			blackPawn:       board.Square(board.A2),
			enPassantSquare: board.A3,
			canEnPassant:    true,
			sideToMove:      board.White,
			expectedMoves:   board.Bitboard(0).Set(board.B3).Set(board.B4).Set(board.A3),
		},
		{
			name:            "Black - En Passant",
			whitePawn:       board.Square(board.F6),
			blackPawn:       board.Square(board.E6),
			enPassantSquare: board.F5,
			canEnPassant:    true,
			sideToMove:      board.Black,
			expectedMoves:   board.Bitboard(0).Set(board.F5).Set(board.E5),
		},
	}

	for _, tt := range tests {
		t.Run(
			tt.name, func(t *testing.T) {
				cb := buildChessBoardForEnPassant(tt)

				moves := GetPawnMoves(cb)

				movesBitboard := board.Bitboard(0)
				capturedCount := 0
				for _, move := range moves {
					movesBitboard = movesBitboard.Set(move.Target)
					if move.CapturedPiece != board.NoColouredPiece {
						capturedCount++
						if tt.sideToMove == board.White {
							if move.CapturedPiece != board.BlackPawn {
								t.Errorf("got captured %v, expected BlackPawn", move.CapturedPiece)
							}
							if move.Target != tt.enPassantSquare {
								t.Errorf("got capture target %v, expected %v", move.Target, tt.enPassantSquare)
							}
						} else {
							if move.CapturedPiece != board.WhitePawn {
								t.Errorf("got captured %v, expected WhitePawn", move.CapturedPiece)
							}
							if move.Target != tt.enPassantSquare {
								t.Errorf("got capture target %v, expected %v", move.Target, tt.enPassantSquare)
							}
						}
					}
				}

				if tt.canEnPassant && capturedCount != 1 {
					t.Errorf("got %d captures, expected 1 en passant capture", capturedCount)
				}

				if movesBitboard != tt.expectedMoves {
					t.Errorf("Got targets\n%v\nExpected\n%v", movesBitboard, tt.expectedMoves)
				}
			})
	}

}
