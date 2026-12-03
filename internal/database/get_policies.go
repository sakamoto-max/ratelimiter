package database

import (
	"context"
	"fmt"
	"log"
	"sync/atomic"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sakamoto-max/ratelimiter/internal/domain"
)

type policy struct {
	Name            string
	BucketCapacity  int
	TimeInSeconds   int
	RefillPerSecond float64
}

type LocalPolicies struct {
	ownersAndPolicies atomic.Pointer[map[string]policy]
}

func NewInstanceOfAllPolicies(ctx context.Context, pool *pgxpool.Pool) (*LocalPolicies, error) {
	rows, err := getAllPolicesFromDb(ctx, pool)
	if err != nil {
		return nil, fmt.Errorf("failed to get policies from DB : %w", err)
	}

	defer rows.Close()

	newMap, err := parseTheRows(rows)
	if err != nil {
		return nil, fmt.Errorf("failed to parse the rows : %w", err)
	}

	localP := LocalPolicies{}
	localP.ownersAndPolicies.Store(&newMap)

	return &localP, nil
}

func (a *LocalPolicies) GetPolicy(ownerName string, policyName string) domain.Policy {

	mPtr := a.ownersAndPolicies.Load()
	if mPtr == nil {
		return domain.Policy{}
	}

	p, ok := (*mPtr)[ownerName+"-"+policyName]
	if !ok {
		return domain.Policy{}
	}
	return domain.Policy{
		ResourceName:      p.Name,
		BucketSize:        p.BucketCapacity,
		IntervalInSeconds: p.TimeInSeconds,
		RefillPerSecond:   p.RefillPerSecond,
	}
}

func ConstantPoller(ctx context.Context, timeDurationInSeconds int, pool *pgxpool.Pool, allpolicies *LocalPolicies) {

	ticker := time.NewTicker(time.Second * time.Duration(timeDurationInSeconds))
	for {
		select {
		case <-ticker.C:
			rows, err := getAllPolicesFromDb(ctx, pool)
			if err != nil {
				log.Printf("ERROR : Failed to get policies from DB : %v\n", err)
				continue
			}

			newMap, err := parseTheRows(rows)
			rows.Close()
			if err != nil {
				log.Printf("ERROR : Failed to parse the rows : %v", err)
			}

			if newMap != nil {
				allpolicies.ownersAndPolicies.Swap(&newMap)
			}

		case <-ctx.Done():
			return
		}
	}
}

func getAllPolicesFromDb(ctx context.Context, pool *pgxpool.Pool) (pgx.Rows, error) {

	query := `
	SELECT 
    	OWNERS.NAME,
    	POLICIES.RESOURCE,
    	POLICIES.BUCKET_CAPACITY,
    	POLICIES.TIME_IN_SECONDS,
    	POLICIES.REFILL_RATE_PER_SECOND
	FROM 
   		POLICIES
	INNER JOIN 
   		OWNERS
	ON 
    	POLICIES.OWNER_ID = OWNERS.ID 
	`

	rows, err := pool.Query(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get the policies from DB : %w", err)
	}

	return rows, nil
}

func parseTheRows(rows pgx.Rows) (map[string]policy, error) {

	allPolicies := make(map[string]policy)

	var ownerName string
	var resourceName string
	var bucketCapacity int
	var timeInSeconds int
	var refillRatePerSecond float64

	for rows.Next() {
		err := rows.Scan(&ownerName, &resourceName, &bucketCapacity, &timeInSeconds, &refillRatePerSecond)
		if err != nil {
			return nil, fmt.Errorf("failed to scan the policies : %w", err)
		}

		policy := policy{
			Name:            resourceName,
			BucketCapacity:  bucketCapacity,
			TimeInSeconds:   timeInSeconds,
			RefillPerSecond: refillRatePerSecond,
		}

		allPolicies[ownerName+"-"+resourceName] = policy
	}

	if len(allPolicies) == 0 {
		return nil, nil
	}

	return allPolicies, nil
}
