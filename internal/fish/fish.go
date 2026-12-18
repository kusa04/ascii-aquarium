package fish

import "time"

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
	Duration time.Duration // 〇〇秒間隔で魚が進む
}

func (f Fish) Swim() {
	// 泳ぐスピードはこっちが受け取ってTickerの合図とする（SwimMotionをどれくらいの頻度で更新するか）
	// selectでtickerの合図とキャンセル両方を待つ様にしてキャンセルされたらgoroutineリークを残さず終わる
}

func (f Fish) SwimMotion() {
	// ここに1歩分の泳ぐモーションを定義する
	// Directionと座標はこっちが受け取る
	// 向きと座標情報をつかって位置を更新する
}
