package mine

import (
	"coal-mine/domain"
	"context"
	"time"
)

var _ domain.Miner = (*SmallMiner)(nil)

const (
	SmallHireCost     domain.Coal   = 5
	smallMaxEnergy                  = 30
	smallCoalPerMine  domain.Coal   = 1
	smallMineInterval time.Duration = 3 * time.Second
)

type SmallMiner struct {
	class  domain.MinerClass
	energy int
}

func NewSmallMiner() *SmallMiner {
	return &SmallMiner{
		energy: smallMaxEnergy,
		class:  domain.SmallMinerClass,
	}
}

func (s *SmallMiner) Info() domain.MinerInfo {
	return domain.MinerInfo{
		MinerClass: s.class,
		Energy:     s.energy,
	}
}

func (s *SmallMiner) Run(ctx context.Context) <-chan domain.Coal {
	ch := make(chan domain.Coal)
	ticker := time.NewTicker(smallMineInterval)
	go func() {
		defer close(ch)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				ch <- smallCoalPerMine
				s.energy--
				if s.energy == 0 {
					return
				}
			}
		}
	}()
	return ch
}
