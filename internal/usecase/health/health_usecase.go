package health

import "github.com/fellychandra/laundry-pos-saas/internal/domain/health"

type Usecase struct{}

func NewUsecase() *Usecase {
	return &Usecase{}
}

func (u *Usecase) Check() health.Status {
	return health.Status{
		Status: "ok",
	}
}
