package mine

import (
	"coal-mine/domain"
	"context"
	"time"
)

var _ domain.Miner = (*SmallMiner)(nil)

const (
	NormalHireCost     domain.Coal   = 50
	normalMaxEnergy                  = 45
	normalCoalPerMine  domain.Coal   = 3
	normalMineInterval time.Duration = time.Second * 2
)

type NormalMiner struct {
	class  domain.MinerClass
	energy int
}

func newNormalMiner() *NormalMiner {
	return &NormalMiner{
		class:  domain.NormalMinerClass,
		energy: normalMaxEnergy,
	}
}

func (n *NormalMiner) Info() domain.MinerInfo {
	return domain.MinerInfo{
		MinerClass: n.class,
		Energy:     n.energy,
	}
}

func (n *NormalMiner) Run(ctx context.Context) <-chan domain.Coal {
	ch := make(chan domain.Coal)
	ticker := time.NewTicker(normalMineInterval)
	go func() {
		defer close(ch)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				ch <- normalCoalPerMine
				n.energy--
				if n.energy == 0 {
					return
				}
			}
		}
	}()
	return ch
}
