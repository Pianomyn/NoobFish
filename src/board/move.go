package board

type Move struct {
	Source        Square
	Target        Square
	SourcePiece   ColouredPiece
	CapturedPiece ColouredPiece

	PromotionTo Piece
	DoublePush  bool
	CastleKing  bool
	CastleQueen bool
	Promotion   bool
	EnPassant   bool

	EnPassantCaptureSquare Square
}
