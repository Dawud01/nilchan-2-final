package mine

import (
	"coal-mine/domain"
	"context"
	"errors"
	"time"
)

type Mine struct {
	balance    domain.Coal
	miners     []domain.Miner
	minerStats map[domain.MinerClass]int
	equipment  map[domain.EquipmentType]domain.Equipment
	cancel     context.CancelFunc
	ctx        context.Context
	startTime  time.Time
}
type Stats struct {
	Balance     domain.Coal
	MinerStats  map[domain.MinerClass]int
	Equipment   map[domain.EquipmentType]domain.Equipment
	Elapsedtime string
}

func NewMine() *Mine {
	ctx, cancel := context.WithCancel(context.Background())
	return &Mine{
		balance:    0,
		miners:     []domain.Miner{},
		minerStats: map[domain.MinerClass]int{},
		equipment:  domain.AvailableEquipment,
		cancel:     cancel,
		ctx:        ctx,
		startTime:  time.Now(),
	}
}
func (m *Mine) Start() {
	ticker := time.NewTicker(time.Second)

	go func() {
		defer ticker.Stop()
		for {

			select {
			case <-m.ctx.Done():
				return
			case <-ticker.C:
				m.balance++
			}
		}
	}()
}
func (m *Mine) GetMiners() []domain.Miner {
	return m.miners
}
func (m *Mine) GetEquipment() map[domain.EquipmentType]domain.Equipment {
	return m.equipment
}

func (m *Mine) HireMiner(minerClass domain.MinerClass) error {
	var miner domain.Miner
	var cost domain.Coal
	switch minerClass {
	case domain.SmallMinerClass:
		cost = SmallHireCost
		miner = NewSmallMiner()
	case domain.NormalMinerClass:
		cost = NormalHireCost
		miner = newNormalMiner()
	case domain.StrongMinerClass:
		cost = StrongHireCost
		miner = NewStrongMiner()
	}
	if m.balance < cost {
		return errors.New("Not enough money")
	}
	m.balance -= cost
	ch := miner.Run(m.ctx)
	go func() {
		for coal := range ch {
			m.balance += coal
		}
	}()
	m.miners = append(m.miners, miner)
	m.minerStats[minerClass]++
	return nil
}

func (m *Mine) BuyEquipment(equipmentType domain.EquipmentType) error {

	equipment, ok := m.equipment[equipmentType]
	if !ok {
		return errors.New("equipment not found")
	}
	if equipment.IsBought {
		return errors.New("equipment is bought")
	}
	if m.balance < equipment.Cost {
		return errors.New("low balance not enough money")
	}
	m.balance -= equipment.Cost
	equipment.IsBought = true
	m.equipment[equipmentType] = equipment
	return nil
}

func (m *Mine) Stop() {
	m.cancel()
}

func (s *Mine) GetStats() *Stats {
	return &Stats{
		Balance:     s.balance,
		MinerStats:  s.minerStats,
		Equipment:   s.equipment,
		Elapsedtime: time.Since(s.startTime).String(),
	}
}
