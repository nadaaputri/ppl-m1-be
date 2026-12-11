package integration_usecase

type Usecase struct {
	store integrationStore
}

func New(store integrationStore) *Usecase {
	return &Usecase{store: store}
}
