package types

type Record struct {
	Topic  string `json:"topic"`
	Offset uint64 `json:"offset"`
	Body   string `json:"body"`
	Stamp  string `json:"stamp"`
}

type Topic struct {
	Name   string `json:"name"`
	Head   uint64 `json:"head"`
	Count  int    `json:"count"`
}
