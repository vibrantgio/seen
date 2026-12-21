package face

var NEXT_UNIQUE_ID int

func UniqueId() int {
	NEXT_UNIQUE_ID++
	return NEXT_UNIQUE_ID
}
