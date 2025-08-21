package app

type UseCases struct {
	Increment IncrementCounterHandler
	Get       GetCounterHandler
}

func NewUseCases(repo CounterRepo) UseCases {
	return UseCases{
		Increment: IncrementCounterHandler{Repo: repo},
		Get:       GetCounterHandler{Repo: repo},
	}
}
