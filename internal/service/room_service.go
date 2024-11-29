package service

import (
	"errors"
	"sync"

	"github.com/s1lentmol/grpc-chat/pkg/crypto"
)

var (
	ErrRoomAlreadyExist       = errors.New("room with the provided short code already exists")
	ErrRoomDoesNotExist       = errors.New("room not found")
	ErrInvalidRoomPassword    = errors.New("invalid password")
	ErrUserAlreadyInRoom      = errors.New("user with the provided user name is already in the chat room")
	ErrUserNotFound           = errors.New("user not found")
	ErrUserMessageQueueClosed = errors.New("user message queue is closed")
	ErrNotOwner               = errors.New("user is not the owner of the rooom")
)

type Message struct {
	Sender string
	Body   string
}

type RoomService interface {
	RoomExists(shortCode string) bool
	CheckPassword(shortCode, password string) error
	CreateRoom(shortCode, name, password, owner string) error
	DeleteRoom(shortCode, userName string) error
	AddUserToRoom(shortCode string, userName string) error
	RemoveUserFromRoom(shortCode string, userName string) error
	GetRoomUsers(shortCode string) ([]string, error)
	IsUserInRoom(shortCode string, userName string) (bool, error)
	BroadcastMessageToRoom(shortCode string, message *Message) error
	GetUserMessage(shortCode string, userName string) (*Message, error)
}

type RoomServiceImpl struct {
	mu                  sync.RWMutex
	rooms               map[string]*room
	maxMessageQueueSize int
}

type room struct {
	shortCode string
	name      string
	password  string
	owner     string
	users     map[string]*user
}

type user struct {
	name         string
	messageQueue chan *Message
}

func NewRoomService(maxMessageQueueSize int) *RoomServiceImpl {
	return &RoomServiceImpl{
		maxMessageQueueSize: maxMessageQueueSize,
		rooms:               make(map[string]*room),
	}
}

func (crs *RoomServiceImpl) RoomExists(shortCode string) bool {
	crs.mu.RLock()
	defer crs.mu.RUnlock()

	_, ok := crs.rooms[shortCode]
	return ok
}

func (crs *RoomServiceImpl) CheckPassword(shortCode, password string) error {
	crs.mu.RLock()
	defer crs.mu.RUnlock()

	room, ok := crs.rooms[shortCode]
	if !ok {
		return ErrRoomDoesNotExist
	}

	if err := crypto.CheckPassword(password, room.password); err != nil {
		if errors.Is(err, crypto.ErrInvalidCredentials) {
			return ErrInvalidRoomPassword
		}

		return err
	}

	return nil
}

func (crs *RoomServiceImpl) CreateRoom(shortCode, name, password, owner string) error {
	crs.mu.Lock()
	defer crs.mu.Unlock()

	if _, ok := crs.rooms[shortCode]; ok {
		return ErrRoomAlreadyExist
	}

	hashedPassword, err := crypto.HashPassword(password)
	if err != nil {
		return err
	}

	crs.rooms[shortCode] = &room{
		shortCode: shortCode,
		name:      name,
		password:  hashedPassword,
		owner:     owner,
		users:     make(map[string]*user),
	}

	return nil
}

func (crs *RoomServiceImpl) DeleteRoom(shortCode, userName string) error {
	crs.mu.Lock()
	defer crs.mu.Unlock()

	room, ok := crs.rooms[shortCode]
	if !ok {
		return ErrRoomDoesNotExist
	}

	if room.owner != userName {
		return ErrNotOwner
	}

	for _, user := range room.users {
		close(user.messageQueue)
	}

	delete(crs.rooms, shortCode)

	return nil
}

func (crs *RoomServiceImpl) AddUserToRoom(shortCode string, userName string) error {
	crs.mu.Lock()
	defer crs.mu.Unlock()

	room, ok := crs.rooms[shortCode]
	if !ok {
		return ErrRoomDoesNotExist
	}

	if _, ok := room.users[userName]; ok {
		return ErrUserAlreadyExists
	}

	room.users[userName] = &user{
		name:         userName,
		messageQueue: make(chan *Message, crs.maxMessageQueueSize),
	}

	return nil
}

func (crs *RoomServiceImpl) RemoveUserFromRoom(shortCode string, userName string) error {
	crs.mu.Lock()
	defer crs.mu.Unlock()

	room, ok := crs.rooms[shortCode]
	if !ok {
		return ErrRoomDoesNotExist
	}

	client, ok := room.users[userName]
	if !ok {
		return ErrUserNotFound
	}

	close(client.messageQueue)
	delete(room.users, userName)

	return nil
}

func (crs *RoomServiceImpl) GetRoomUsers(shortCode string) ([]string, error) {
	crs.mu.RLock()
	defer crs.mu.RUnlock()

	room, ok := crs.rooms[shortCode]
	if !ok {
		return nil, ErrRoomDoesNotExist
	}

	var users []string
	for userName := range room.users {
		users = append(users, userName)
	}

	return users, nil
}

func (crs *RoomServiceImpl) IsUserInRoom(shortCode string, userName string) (bool, error) {
	crs.mu.RLock()
	defer crs.mu.RUnlock()

	room, ok := crs.rooms[shortCode]
	if !ok {
		return false, ErrRoomDoesNotExist
	}

	_, ok = room.users[userName]
	return ok, nil
}

func (crs *RoomServiceImpl) BroadcastMessageToRoom(shortCode string, message *Message) error {
	crs.mu.RLock()
	defer crs.mu.RUnlock()

	room, ok := crs.rooms[shortCode]
	if !ok {
		return ErrRoomDoesNotExist
	}

	for _, user := range room.users {
		if user.name != message.Sender {
			user.messageQueue <- message
		}
	}

	return nil
}

func (crs *RoomServiceImpl) GetUserMessage(shortCode string, userName string) (*Message, error) {
	crs.mu.RLock()

	room, ok := crs.rooms[shortCode]
	if !ok {
		crs.mu.RUnlock()
		return nil, ErrRoomDoesNotExist
	}

	user, ok := room.users[userName]
	if !ok {
		crs.mu.RUnlock()
		return nil, ErrUserNotFound
	}

	crs.mu.RUnlock()
	msg, ok := <-user.messageQueue
	if !ok {
		return nil, ErrUserMessageQueueClosed
	}

	return msg, nil
}
