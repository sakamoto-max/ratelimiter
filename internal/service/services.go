package service

import (
	"github.com/sakamoto-max/ratelimiter/internal/database"
	"github.com/sakamoto-max/ratelimiter/internal/repository"
	"github.com/sakamoto-max/ratelimiter/internal/repository/cache"
)

type Service struct {
	Owner  *Owner
	Grpc   *Grpc
	Policy *Policy
}

func NewService(cache *cache.Cache, repo *repository.Db, localPolicies *database.LocalPolicies) *Service {
	return &Service{
		Owner:  &Owner{cache: cache, pg: repo},
		Grpc:   &Grpc{Cache: cache, Pg: repo, LocalPolicies: localPolicies},
		Policy: &Policy{pg: repo, cache: cache},
	}
}
