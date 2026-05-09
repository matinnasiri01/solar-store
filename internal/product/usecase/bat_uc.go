package usecase

import "solarstore/internal/product/entity"

type BatteryUseCase interface {
	GetAllBat() []entity.Battery
	GetBatWithOps() entity.Battery
}
