package fish

type Fish struct {
	Coordinate Coordinate
	Speed      Speed
	Direction  Direction
}

// 魚の今いる座標
type Coordinate struct {
	XAxis float64
	YAxis float64
}

// 魚の向き
type Direction struct {
	Right bool // falseの時は左向き
}

// 泳ぐスピード
type Speed struct {
	NumOfLetters int // 毎秒〇〇文字分進む
}
