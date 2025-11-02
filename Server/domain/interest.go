package domain

import (
	"context"

	"github.com/neo4j/neo4j-go-driver/v5/neo4j"
)

type Interest struct {
	Name  string `json:"name"`
	Color string `json:"color"`
}

type InterestRepository interface {
	Create(Interest, context.Context) (*Interest, error)
	Update(Interest, context.Context) (*Interest, error)
	Delete(string, context.Context) error
	FindByName(string, context.Context) (*Interest, error)
	GetAll(context.Context) ([]Interest, error)
}

func MapNodeToInterest(node neo4j.Node) Interest {
	props := node.Props

	interest := Interest{}

	if val, ok := props["name"].(string); ok {
		interest.Name = val
	}

	if val, ok := props["color"].(string); ok {
		interest.Color = val
	}

	return interest
}
