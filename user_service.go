package main

import (
	"sync"
)

type UserService struct {
	users  map[int]User
	mu     sync.RWMutex
	nextID int
}

func NewUserService() *UserService {
	return &UserService{
		users:  make(map[int]User),
		nextID: 1,
	}
}

func (s *UserService) Create(user User) User {
	s.mu.Lock()
	defer s.mu.Unlock()
	user.ID = s.nextID
	s.nextID++
	s.users[user.ID] = user
	return user
}

func (s *UserService) GetAll() []User {
	s.mu.RLock()
	defer s.mu.RUnlock()
	users := make([]User, 0, len(s.users))
	for _, u := range s.users {
		users = append(users, u)
	}
	return users
}

func (s *UserService) GetByID(id int) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	u, ok := s.users[id]
	return u, ok
}

func (s *UserService) Update(id int, user User) (User, bool) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.users[id]
	if !exists {
		return User{}, false
	}
	user.ID = id
	s.users[id] = user
	return user, true
}

func (s *UserService) Delete(id int) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, exists := s.users[id]
	if !exists {
		return false
	}
	delete(s.users, id)
	return true
}
