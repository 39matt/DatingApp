package repository

import (
	"Server/domain"
	"context"
	"errors"
	"fmt"
	"log"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type userRepository struct {
	database neo4j.DriverWithContext
}

func NewUserRepository(db neo4j.DriverWithContext) domain.UserRepository {
	return &userRepository{database: db}
}

func (u userRepository) Create(user domain.User, ctx context.Context) (*domain.User, error) {
	query := `
			CREATE (u:User {username: $username, password: $password})
			RETURN u.username
		`
	session := u.database.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		_, err := tx.Run(ctx, query, map[string]any{
			"username": user.Username,
			"password": user.Password,
			"name":     user.Name,
			"surname":  user.Surname,
			"age":      user.Age,
		})
		return nil, err
	})
	if err != nil {
		log.Printf("Failed to register user: %v", err)
		return nil, errors.New(fmt.Sprintf("Failed to register user: %v", err))
	}
	return &user, nil
}

func (u userRepository) Update(user domain.User, ctx context.Context) (*domain.User, error) {
	query := `
		MATCH (u:User {username: $username})
		SET u.name = $name,
			u.surname = $surname,
			u.age = $age
		RETURN u
	`
	session := u.database.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	_, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		_, txErr := tx.Run(ctx, query, map[string]any{
			"username": user.Username,
			"name":     user.Name,
			"surname":  user.Surname,
			"age":      user.Age,
		})
		return nil, txErr
	})
	if err != nil {
		return nil, errors.New(fmt.Sprintf("Failed to update user: %v", err))
	}
	return &user, nil
}

func (u userRepository) Delete(user domain.User, ctx context.Context) error {
	//TODO implement me
	panic("implement me")
}

func (u userRepository) FindByUsername(username string, ctx context.Context) (*domain.User, error) {
	query := `MATCH (u:User) WHERE u.username = $username RETURN u`

	session := u.database.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, txErr := tx.Run(ctx, query, map[string]any{
			"username": username,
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

		userNode, _ := records[0].Get("u")
		user := domain.MapNodeToUser(userNode.(neo4j.Node))
		return &user, nil
	})
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return result.(*domain.User), nil
}

func (u userRepository) AddUserInterest(username string, interestName string, ctx context.Context) error {
	query := `MATCH (u:User {username: $username})
				MATCH (i:Interest {name: $interestName})
				MERGE (u)-[r:HAS_INTEREST]->(i)
				ON CREATE SET r.strength = 1
				RETURN u, i`

	session := u.database.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	result, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		_, txErr := tx.Run(ctx, query, map[string]any{
			"username":     username,
			"interestName": interestName,
		})
		if txErr != nil {
			return nil, txErr
		}

		return nil, nil
	})
	if err != nil {
		return nil
	}
	if result == nil {
		return nil
	}
	return nil
}

func (u userRepository) GetUserInterests(username string, ctx context.Context) ([]domain.Interest, error) {
	query := `MATCH (u:User {username: $username})-[:HAS_INTEREST]->(i:Interest) 
				RETURN i`

	session := u.database.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, txErr := tx.Run(ctx, query, map[string]any{
			"username": username,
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
	if result == nil {
		return nil, nil
	}
	return result.([]domain.Interest), nil
}

func (u userRepository) UpdateUserInterests(username string, interests []string, ctx context.Context) ([]domain.Interest, error) {
	query := `
        MATCH (u:User {username: $username})
        OPTIONAL MATCH (u)-[r:HAS_INTEREST]->(:Interest)
        DELETE r
        WITH u
        UNWIND $interests AS interestName
        WITH u, trim(interestName) AS interestName
        WHERE interestName <> ""
        MERGE (i:Interest {name: interestName})
        MERGE (u)-[:HAS_INTEREST]->(i)
        RETURN collect(i) AS interests
    `

	session := u.database.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	result, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, txErr := tx.Run(ctx, query, map[string]any{
			"username":  username,
			"interests": interests,
		})
		if txErr != nil {
			return nil, txErr
		}

		record, err := res.Single(ctx)
		if err != nil {
			return nil, err
		}

		rawInterests, ok := record.Get("interests")
		if !ok {
			return []domain.Interest{}, nil
		}

		nodes, ok := rawInterests.([]any)
		if !ok {
			return []domain.Interest{}, nil
		}

		updatedInterests := make([]domain.Interest, 0, len(nodes))
		for _, n := range nodes {
			node, ok := n.(neo4j.Node)
			if !ok {
				continue
			}
			updatedInterests = append(updatedInterests, domain.MapNodeToInterest(node))
		}

		return updatedInterests, nil
	})

	if err != nil {
		return nil, err
	}

	return result.([]domain.Interest), nil
}

func (u *userRepository) GetRecommendations(username string, limit int, ctx context.Context) ([]domain.Recommendation, error) {
	query := `
			MATCH (me:User {username: $username})-[:HAS_INTEREST]->(i:Interest)
			MATCH (other:User)-[:HAS_INTEREST]->(i)
			MATCH (other)-[:HAS_INTEREST]->(allI:Interest)
			WHERE me <> other
			  AND NOT (me)-[:PASSED|MATCHED|LIKED]->(other)
			WITH other, 
				 collect(DISTINCT {name: i.name, color: i.color}) AS sharedInterests, 
				 count(DISTINCT i) AS commonCount,
				 collect(DISTINCT {name: allI.name, color: allI.color}) AS allInterests
			RETURN other.username AS username,
				   other.name AS name,
				   other.surname AS surname,
				   other.age AS age,
				   allInterests AS interests,
				   commonCount,
				   sharedInterests
			ORDER BY commonCount DESC
			LIMIT $limit
	`

	session := u.database.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, err := tx.Run(ctx, query, map[string]any{
			"username": username,
			"limit":    limit,
		})
		if err != nil {
			return nil, err
		}
		records, err := res.Collect(ctx)
		if err != nil {
			return nil, err
		}

		var recommendations []domain.Recommendation
		for _, record := range records {
			rec := domain.Recommendation{
				Username:        record.Values[0].(string),
				Name:            record.Values[1].(string),
				Surname:         record.Values[2].(string),
				Age:             int(record.Values[3].(int64)),
				CommonInterests: int(record.Values[5].(int64)),
			}

			if arr, ok := record.Values[4].([]any); ok {
				rec.Interests = make([]domain.Interest, 0, len(arr))
				for _, item := range arr {
					if m, ok := item.(map[string]any); ok {
						rec.Interests = append(rec.Interests, domain.Interest{
							Name:  m["name"].(string),
							Color: m["color"].(string),
						})
					}
				}
			}

			if arr, ok := record.Values[6].([]any); ok {
				rec.SharedInterests = make([]domain.Interest, 0, len(arr))
				for _, item := range arr {
					if m, ok := item.(map[string]any); ok {
						rec.SharedInterests = append(rec.SharedInterests, domain.Interest{
							Name:  m["name"].(string),
							Color: m["color"].(string),
						})
					}
				}
			}

			recommendations = append(recommendations, rec)
		}
		return recommendations, nil
	})
	if err != nil {
		return nil, err
	}
	return result.([]domain.Recommendation), nil
}

func (u *userRepository) SendLike(from string, to string, ctx context.Context) error {
	query := `
			MATCH (u1:User {username: $from})
			MATCH (u2:User {username: $to})
			MERGE (u1)-[r:LIKED]->(u2)
			ON CREATE SET r.strength = 1
			
			WITH u1, u2, r
			OPTIONAL MATCH (u2)-[existingLike:LIKED]->(u1)
			
			WITH u1, u2, r, existingLike
			FOREACH (_ IN CASE WHEN existingLike IS NOT NULL THEN [1] ELSE [] END |
				MERGE (u1)-[:MATCHED]->(u2)
				MERGE (u2)-[:MATCHED]->(u1)
				DELETE r, existingLike
			)
			
			RETURN u1, u2
			`

	session := u.database.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	result, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		_, txErr := tx.Run(ctx, query, map[string]any{
			"from": from,
			"to":   to,
		})
		if txErr != nil {
			return nil, txErr
		}

		return nil, nil
	})
	if err != nil {
		return nil
	}
	if result == nil {
		return nil
	}
	return nil
}

func (u *userRepository) SendPass(from string, to string, ctx context.Context) error {
	query := `
			MATCH (u1:User {username: $from})
			MATCH (u2:User {username: $to})
			MERGE (u1)-[r:PASSED]->(u2)
			ON CREATE SET r.strength = 1
			RETURN u1, u2
			`

	session := u.database.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeWrite})
	defer session.Close(ctx)

	result, err := session.ExecuteWrite(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		_, txErr := tx.Run(ctx, query, map[string]any{
			"from": from,
			"to":   to,
		})
		if txErr != nil {
			return nil, txErr
		}

		return nil, nil
	})
	if err != nil {
		return nil
	}
	if result == nil {
		return nil
	}
	return nil
}

func (u *userRepository) GetMatches(username string, ctx context.Context) ([]domain.User, error) {
	query := `MATCH (u1:User {username: $username})-[:MATCHED]->(u2: User) 
				RETURN u2`

	session := u.database.NewSession(ctx, neo4j.SessionConfig{AccessMode: neo4j.AccessModeRead})
	defer session.Close(ctx)

	result, err := session.ExecuteRead(ctx, func(tx neo4j.ManagedTransaction) (any, error) {
		res, txErr := tx.Run(ctx, query, map[string]any{
			"username": username,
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

		users := make([]domain.User, 0, len(records))
		for _, record := range records {
			userNode, _ := record.Get("u2")
			user := domain.MapNodeToUser(userNode.(neo4j.Node))
			users = append(users, user)
		}
		return users, nil
	})
	if err != nil {
		return nil, err
	}
	if result == nil {
		return nil, nil
	}
	return result.([]domain.User), nil
}
