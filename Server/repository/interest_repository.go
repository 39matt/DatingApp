package repository

import (
	"Server/domain"
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type interestRepository struct {
	database neo4j.DriverWithContext
}

func (i interestRepository) Create(interest domain.Interest, ctx context.Context) (*domain.Interest, error) {
	query := `
			CREATE (i:Interest {name: $name, color: $color})
			RETURN i.name
		`
	session := i.database.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		_, err := tx.Run(ctx, query, map[string]any{
			"name":  interest.Name,
			"color": interest.Color,
		})
		return nil, err
	})
	if err != nil {
		log.Printf("Failed to create interest: %v", err)
		return nil, errors.New(fmt.Sprintf("Failed to create interest: %v", err))
	}
	return &interest, nil
}

func (i interestRepository) Update(interest domain.Interest, ctx context.Context) (*domain.Interest, error) {
	//TODO implement me
	panic("implement me")
}

func (r *interestRepository) Delete(interestName string, ctx context.Context) error {
	session := r.database.NewSession(
		ctx,
		neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite},
	)
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		query := `MATCH (i:Interest {name: $interestName}) DETACH DELETE i`
		_, err := tx.Run(ctx, query, map[string]any{
			"interestName": interestName,
		})
		return nil, err
	})
	return err
}

func (i interestRepository) FindByName(name string, ctx context.Context) (*domain.Interest, error) {
	query := `MATCH (i:Interest) WHERE i.name = $name RETURN i`

	session := i.database.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, txErr := tx.Run(ctx, query, map[string]any{
			"name": name,
		})
		if txErr != nil {
			return nil, txErr
		}

		records, resultErr := res.Collect(ctx)
		if resultErr != nil {
			return nil, resultErr
		}
		if len(records) == 0 {
			return nil, nil
		}

		userNode, _ := records[0].Get("i")
		interest := domain.MapNodeToInterest(userNode.(neo4j.Node))
		return &interest, nil
	})
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return result.(*domain.Interest), nil
}

func (i interestRepository) GetAll(ctx context.Context) ([]domain.Interest, error) {
	query := `MATCH (i:Interest) WHERE i.name <> "" RETURN i`

	session := i.database.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, txErr := tx.Run(ctx, query, map[string]any{})
		if txErr != nil {
			return nil, txErr
		}

		records, resultErr := res.Collect(ctx)
		if resultErr != nil {
			return nil, resultErr
		}
		if len(records) == 0 {
			return nil, nil
		}

		interests := make([]domain.Interest, 0, len(records))
		for _, record := range records {
			userNode, _ := record.Get("i")
			interest := domain.MapNodeToInterest(userNode.(neo4j.Node))
			interests = append(interests, interest)
		}
		return interests, nil
	})
	if err != nil {
		return nil, err
	}
	return result.([]domain.Interest), nil
}

func NewInterestRepository(db neo4j.DriverWithContext) domain.InterestRepository {
	return &interestRepository{database: db}
}
