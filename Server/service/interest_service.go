package service

import (
	"Server/domain"
	"context"
	"errors"
	"fmt"
)

type InterestService struct {
	interestRepository domain.InterestRepository
}

func NewInterestService(interestRepository domain.InterestRepository) *InterestService {
	return &InterestService{interestRepository: interestRepository}
}

func (service *InterestService) CreateNewInterest(interest domain.Interest, ctx context.Context) (*domain.Interest, error) {

	existingInterest, err := service.interestRepository.FindByName(interest.Name, ctx)
	if err != nil {
		return nil, err
	}
	if existingInterest != nil {
		return nil, errors.New(fmt.Sprintf("interest with name %s already exists", existingInterest.Name))
	}

	_, err = service.interestRepository.Create(interest, ctx)
	if err != nil {
		return nil, err
	}
	return &interest, nil
}

func (service *InterestService) GetAllInterests(ctx context.Context) ([]domain.Interest, error) {
	interests, err := service.interestRepository.GetAll(ctx)
	if err != nil {
		return nil, err
	}
	return interests, nil
}

func (s *InterestService) DeleteInterest(interestName string, ctx context.Context) error {

	err := s.interestRepository.Delete(interestName, ctx)
	if err != nil {
		return fmt.Errorf("failed to delete interest '%s': %v", interestName, err)
	}

	return nil
}
