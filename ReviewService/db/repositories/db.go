
package repositories

type Storage struct{
	ReviewRepository ReviewRepository
}

func NewStorage() *Storage{
	return &Storage{
		ReviewRepository: &ReviewRepositoryImpl{},
	}
}