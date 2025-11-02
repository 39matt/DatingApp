package domain

import (
	"context"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type User struct {
	Username string `json:"username"`
	Password string `json:"password"`
	Name     string `json:"name"`
	Surname  string `json:"surname"`
	Age      int    `json:"age"`
}

type UserRepository interface {
	Create(User, context.Context) (*User, error)
	Update(User, context.Context) (*User, error)
	Delete(User, context.Context) error
	FindByUsername(string, context.Context) (*User, error)
	AddUserInterest(string, string, context.Context) error
	GetUserInterests(string, context.Context) ([]Interest, error)
	UpdateUserInterests(string, []string, context.Context) ([]Interest, error)
	GetRecommendations(string, int, context.Context) ([]Recommendation, error)
	SendLike(string, string, context.Context) error
	SendPass(string, string, context.Context) error
	GetMatches(string, context.Context) ([]User, error)
}

func MapNodeToUser(node neo4j.Node) User {
	props := node.Props

	user := User{}

	if val, ok := props["username"].(string); ok {
		user.Username = val
	}

	if val, ok := props["password"].(string); ok {
		user.Password = val
	}

	if val, ok := props["name"].(string); ok {
		user.Name = val
	}

	if val, ok := props["surname"].(string); ok {
		user.Surname = val
	}

	if val, ok := props["age"].(int64); ok {
		user.Age = int(val)
	}

	return user
}
