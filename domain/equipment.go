package domain

type EquipmentType int

type Equipment struct {
	EquipmentType EquipmentType
	Name          string
	Cost          Coal
	IsBought      bool
}

const (
	Pickaxes EquipmentType = iota
	Ventilation
	Wagons
)

var AvailableEquipment = map[EquipmentType]Equipment{
	Pickaxes: Equipment{
		EquipmentType: Pickaxes,
		Name:          "pickaxes",
		Cost:          3000,
		IsBought:      false,
	}, Ventilation: Equipment{
		EquipmentType: Ventilation,
		Name:          "ventilation",
		Cost:          15000,
		IsBought:      false,
	}, Wagons: Equipment{
		EquipmentType: Wagons,
		Name:          "wagons",
		Cost:          50000,
		IsBought:      false,
	},
}
