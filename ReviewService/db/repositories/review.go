package repositories

import "database/sql"

type ReviewRepository interface{

}

type ReviewRepositoryImpl struct{
	db * sql.DB
}

func NewReviewRepository(db * sql.DB) ReviewRepository{
	return &ReviewRepositoryImpl{
		db:db,
	}
}