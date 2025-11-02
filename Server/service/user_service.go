package service

import (
	"Server/domain"
	"context"
	"errors"
	"fmt"
)

type UserService struct {
	userRepository domain.UserRepository
}

func NewUserService(userRepository domain.UserRepository) *UserService {
	return &UserService{userRepository: userRepository}
}

func (service *UserService) CreateNewUser(user domain.User, ctx context.Context) (*domain.User, error) {

	existingUser, err := service.userRepository.FindByUsername(user.Username, ctx)
	if err != nil {
		return nil, err
	}
	if existingUser != nil {
		return nil, errors.New(fmt.Sprintf("user with username %s already exists", user.Username))
	}

	_, err = service.userRepository.Create(user, ctx)
	if err != nil {
		return nil, err
	}
	return &user, nil
}

func (service *UserService) Authorize(username string, password string, ctx context.Context) (*domain.User, error) {

	existingUser, err := service.userRepository.FindByUsername(username, ctx)
	if err != nil {
		return nil, err
	}
	if existingUser == nil {
		return nil, nil
	}
	if existingUser.Password != password {
		return nil, errors.New("incorrect username or password")
	}
	return existingUser, nil
}

func (service *UserService) GetProfileData(username string, ctx context.Context) (*domain.User, error) {

	user, err := service.userRepository.FindByUsername(username, ctx)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (service *UserService) UpdateProfile(user domain.User, ctx context.Context) (*domain.User, error) {

	updatedUser, err := service.userRepository.Update(user, ctx)
	if err != nil {
		return nil, err
	}
	return updatedUser, nil
}

func (service *UserService) AddUserInterest(username string, interestName string, ctx context.Context) error {
	err := service.userRepository.AddUserInterest(username, interestName, ctx)
	if err != nil {
		return err
	}
	return nil
}

func (service *UserService) GetUserInterests(username string, ctx context.Context) ([]domain.Interest, error) {
	interests, err := service.userRepository.GetUserInterests(username, ctx)
	if err != nil {
		return nil, err
	}
	return interests, nil
}

func (service *UserService) UpdateUserInterests(username string, interests []string, ctx context.Context) ([]domain.Interest, error) {
	newInterests, err := service.userRepository.UpdateUserInterests(username, interests, ctx)
	if err != nil {
		return nil, err
	}
	return newInterests, nil
}

func (service *UserService) GetRecommendations(username string, limit int, ctx context.Context) ([]domain.Recommendation, error) {
	recommendations, err := service.userRepository.GetRecommendations(username, limit, ctx)
	if err != nil {
		return nil, err
	}
	return recommendations, nil
}

func (service *UserService) SendLike(from string, to string, ctx context.Context) error {
	err := service.userRepository.SendLike(from, to, ctx)
	if err != nil {
		return err
	}
	return nil
}

func (service *UserService) SendPass(from string, to string, ctx context.Context) error {
	err := service.userRepository.SendPass(from, to, ctx)
	if err != nil {
		return err
	}
	return nil
}

func (service *UserService) GetMatches(username string, ctx context.Context) ([]domain.User, error) {
	users, err := service.userRepository.GetMatches(username, ctx)
	if err != nil {
		return users, err
	}
	return users, nil
}
