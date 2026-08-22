package service

import (
	"fmt"

	r "github.com/Projets-Dev-Commun/Mice-server/internal/repository"
	u "github.com/Projets-Dev-Commun/Mice-server/internal/utils"
)

type MsgService interface {
	GetUserMessages(username string) ([]u.Message, error)
	StoreJSONMessage(msg u.Message) error
}

type msgServiceImpl struct {
	repo r.MsgRepo
}

func NewMessageService(repo r.MsgRepo) MsgService {
	return &msgServiceImpl{repo: repo}
}

func (s *msgServiceImpl) GetUserMessages(username string) ([]u.Message, error) {
	if username == "" {
		return nil, fmt.Errorf("%w: Username cannot be empty", u.ErrBadRequest)
	}

	msgs, err := s.repo.GetUnreadMessagesByUsername(username)
	if err != nil {
		return nil, fmt.Errorf("An error occured: %w", err)
	}
	return msgs, err
}

func (s *msgServiceImpl) StoreJSONMessage(msg u.Message) error {
	if msg.Message == "" || msg.Source == "" || msg.Target == "" {
		return fmt.Errorf("One (or more) of the mandatory fields is empty")
	}
	code := s.repo.StoreNewMessage(msg)
	if code != 0 {
		return fmt.Errorf("An error occured while saving the message to the DB.")
	}
	return nil
}
