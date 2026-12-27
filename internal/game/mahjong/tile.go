package mahjong

import (
	"fmt"
)

var tileNames = []string{"条", "筒", "万"}

// 字牌名次：Index 31~37 对应 东南西北中发白
var honorNames = []string{"", "东", "南", "西", "北", "中", "发", "白"}

// 数牌(id 0~107)与字牌(id 108~135)的分界
const honorIDStart = 108

type Tile struct {
	Id    int
	Suit  int //花色: 0条 1筒 2万 3字
	Rank  int //点数: 数牌1~9, 字牌1~7(东南西北中发白)
	Index int //索引: 1~9, 11~19, 21~29, 31~37
}

func (t *Tile) String() string {
	if t.Suit == 3 {
		return honorNames[t.Rank]
	}
	return fmt.Sprintf("%d%s", t.Rank, tileNames[t.Suit])
}

func (t *Tile) Equals(other *Tile) bool {
	return t.Index == other.Index
}

func TileFromIndex(idx int) *Tile {
	if idx < 0 || idx > MaxTileIndex || idx%10 == 0 {
		return nil
	}
	if idx > 30 {
		return &Tile{Suit: 3, Rank: idx - 30, Index: idx}
	}
	return &Tile{
		Suit:  idx / 10,
		Rank:  idx % 10,
		Index: idx,
	}
}

func IndexFromID(id int) int {
	if id < 0 {
		panic(fmt.Errorf("ilegal tile id: %d", id))
	}
	// 字牌：108~135，每4张同牌，共7种 -> Index 31~37
	if id >= honorIDStart {
		return 31 + (id-honorIDStart)/4
	}
	var (
		tmp = id / 4
		h   = tmp / 9
		v   = tmp%9 + 1
		i   = h*10 + v
	)

	return i
}

//id: 0~3 -> 1条  4~7 -> 2条 ...  0~35=>条 36~71=>筒 72~107=>万
//108~135=>字(东南西北中发白)
func TileFromID(id int) *Tile {
	if id < 0 {
		panic("illegal tile id")
	}
	if id >= honorIDStart {
		rank := (id-honorIDStart)/4 + 1
		return &Tile{Suit: 3, Rank: rank, Index: 30 + rank, Id: id}
	}

	var (
		tmp = id / 4
		h   = tmp / 9
		v   = tmp%9 + 1
		i   = h*10 + v
	)

	return &Tile{Suit: h, Rank: v, Index: i, Id: id}
}
