package domain

import "context"

type Coal int
type MinerClass int

const (
	SmallMinerClass MinerClass = iota
	NormalMinerClass
	StrongMinerClass
)

type MinerInfo struct {
	MinerClass MinerClass
	Energy     int
}

type Miner interface {
	Run(ctx context.Context) <-chan Coal
	Info() MinerInfo
}
