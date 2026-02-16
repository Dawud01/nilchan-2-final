package mine

import (
	"coal-mine/domain"
	"context"
	"time"
)

var _ domain.Miner = (*SmallMiner)(nil)

const (
	StrongHireCost     domain.Coal   = 450
	strongMaxEnergy                  = 60
	strongMineInterval time.Duration = time.Second
)

type StrongMiner struct {
	coalPerMine domain.Coal
	class       domain.MinerClass
	energy      int
}

func NewStrongMiner() *StrongMiner {
	return &StrongMiner{
		coalPerMine: 10,
		class:       domain.StrongMinerClass,
		energy:      strongMaxEnergy,
	}
}

func (s *StrongMiner) Info() domain.MinerInfo {
	return domain.MinerInfo{
		MinerClass: s.class,
		Energy:     s.energy,
	}
}

func (s *StrongMiner) Run(ctx context.Context) <-chan domain.Coal {
	ch := make(chan domain.Coal)
	ticker := time.NewTicker(strongMineInterval)
	go func() {
		defer close(ch)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				ch <- s.coalPerMine
				s.coalPerMine += 3
				s.energy--
				if s.energy == 0 {
					return
				}

			}

		}

	}()
	return ch
}
