package movement

import (
	"noobfish/attacks"
	"noobfish/board"
)

func GetPawnMoves(cb *board.ChessBoard) []board.Move {
	moves := make([]board.Move, 0, 64)
	sideToMove := cb.SideToMove
	takes := attacks.PawnAttackTables
	pushes := attacks.PawnPushTables

	pawns := cb.Pieces[sideToMove][board.Pawn]

	for pawns > 0 {
		source := board.GetNextPieceSquare(&pawns)

		// TODO: Check for blockers in pushes
		targets := pushes[sideToMove][source] | (takes[sideToMove][source] & cb.Colours[board.GetOtherSide(sideToMove)])

		for targets > 0 {
			target := board.GetNextPieceSquare(&targets)

			// Promotion
			targetBB := board.Bitboard(1) << target
			if (cb.SideToMove == board.White && board.Rank8Mask&targetBB << target != 0) ||
				(cb.SideToMove == board.Black && board.Rank1Mask&targetBB << target != 0) {
				for _, promotionPiece := range board.AllPieces {
					moves = append(moves, board.Move{
						Source:        source,
						Target:        target,
						SourcePiece:   cb.Mailbox[source],
						CapturedPiece: cb.Mailbox[target],
						Promotion:     true,
						PromotionTo:   promotionPiece,
					})
				}
				continue
			}

			moves = append(moves, board.Move{
				Source:        source,
				Target:        target,
				SourcePiece:   cb.Mailbox[source],
				CapturedPiece: cb.Mailbox[target],
				DoublePush:    max(source, target)-min(source, target) == 16,
			})
		}

		// En Passant
		if cb.EnPassantSquare != board.NoSquare {
			if attacks.PawnAttackTables[cb.SideToMove][source]&
				board.Bitboard(1<<cb.EnPassantSquare) != 0 {
				var capturedPieceSquare board.Square

				// Safe, won't be out of bounds in standard chess
				if cb.SideToMove == board.White {
					capturedPieceSquare = board.Square(int8(cb.EnPassantSquare) + board.S)
				} else {
					capturedPieceSquare = board.Square(int8(cb.EnPassantSquare) + board.N)
				}

				moves = append(moves, board.Move{
					Source:        source,
					Target:        cb.EnPassantSquare,
					SourcePiece:   cb.Mailbox[source],
					CapturedPiece: cb.Mailbox[capturedPieceSquare],
					EnPassant:     true,
					EnPassantCaptureSquare: capturedPieceSquare,
				})

			}
		}
	}
	return moves
}
