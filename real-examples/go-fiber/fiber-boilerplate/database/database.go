package database

import (
	"errors"
	"sort"
	"strconv"
	"sync"
	"time"

	"fiber-boilerplate/app/models"

	"gorm.io/gorm"
)

// DatabaseConfig is kept for API compatibility. All values are ignored because
// this project now runs fully in memory without any external database.
type DatabaseConfig struct {
	Driver   string
	Host     string
	Username string
	Password string
	Port     int
	Database string
}

// Database is a concurrency-safe in-memory store backed by maps.
type Database struct {
	mu         sync.RWMutex
	roles      map[uint]models.Role
	users      map[uint]models.User
	nextRoleID uint
	nextUserID uint
}

var ErrNotFound = errors.New("record not found")

func gormModel(id uint, t time.Time) gorm.Model {
	return gorm.Model{ID: id, CreatedAt: t, UpdatedAt: t}
}

// New creates an in-memory database and seeds default roles.
func New(_ *DatabaseConfig) (*Database, error) {
	db := &Database{
		roles:      make(map[uint]models.Role),
		users:      make(map[uint]models.User),
		nextRoleID: 1,
		nextUserID: 1,
	}
	db.seed()
	return db, nil
}

func (db *Database) seed() {
	now := time.Now()
	db.roles[db.nextRoleID] = models.Role{
		Model:       gormModel(db.nextRoleID, now),
		Name:        "Administrator",
		Description: "Administrator role (in-memory seed)",
	}
	db.nextRoleID++
	db.roles[db.nextRoleID] = models.Role{
		Model:       gormModel(db.nextRoleID, now),
		Name:        "User",
		Description: "Default user role (in-memory seed)",
	}
	db.nextRoleID++
}

// AutoMigrate is a no-op for the in-memory store.
func (db *Database) AutoMigrate(_ ...interface{}) error {
	return nil
}

func parseID(id string) (uint, bool) {
	v, err := strconv.ParseUint(id, 10, 64)
	if err != nil || v == 0 {
		return 0, false
	}
	return uint(v), true
}

// --- Roles ---

func (db *Database) FindRoles() []models.Role {
	db.mu.RLock()
	defer db.mu.RUnlock()
	roles := make([]models.Role, 0, len(db.roles))
	for _, r := range db.roles {
		roles = append(roles, r)
	}
	sort.Slice(roles, func(i, j int) bool { return roles[i].ID < roles[j].ID })
	return roles
}

func (db *Database) FindRoleByID(id uint) (models.Role, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	role, ok := db.roles[id]
	return role, ok
}

func (db *Database) FindRoleByIDString(id string) (models.Role, bool) {
	parsed, ok := parseID(id)
	if !ok {
		return models.Role{}, false
	}
	return db.FindRoleByID(parsed)
}

func (db *Database) CreateRole(role *models.Role) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	now := time.Now()
	if role.ID == 0 {
		role.ID = db.nextRoleID
		db.nextRoleID++
	}
	role.CreatedAt = now
	role.UpdatedAt = now
	db.roles[role.ID] = *role
	return nil
}

func (db *Database) SaveRole(role *models.Role) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if role.ID == 0 {
		role.ID = db.nextRoleID
		db.nextRoleID++
		role.CreatedAt = time.Now()
	}
	role.UpdatedAt = time.Now()
	db.roles[role.ID] = *role
	return nil
}

func (db *Database) DeleteRole(id uint) {
	db.mu.Lock()
	defer db.mu.Unlock()
	delete(db.roles, id)
}

// --- Users ---

func (db *Database) FindUsers() []models.User {
	db.mu.RLock()
	defer db.mu.RUnlock()
	users := make([]models.User, 0, len(db.users))
	for _, u := range db.users {
		users = append(users, u)
	}
	sort.Slice(users, func(i, j int) bool { return users[i].ID < users[j].ID })
	return users
}

func (db *Database) FindUserByID(id uint) (models.User, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	user, ok := db.users[id]
	return user, ok
}

func (db *Database) FindUserByIDString(id string) (models.User, bool) {
	parsed, ok := parseID(id)
	if !ok {
		return models.User{}, false
	}
	return db.FindUserByID(parsed)
}

func (db *Database) FindUserByName(name string) (models.User, bool) {
	db.mu.RLock()
	defer db.mu.RUnlock()
	for _, u := range db.users {
		if u.Name == name {
			return u, true
		}
	}
	return models.User{}, false
}

func (db *Database) CreateUser(user *models.User) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	now := time.Now()
	if user.ID == 0 {
		user.ID = db.nextUserID
		db.nextUserID++
	}
	user.CreatedAt = now
	user.UpdatedAt = now
	db.users[user.ID] = *user
	return nil
}

func (db *Database) SaveUser(user *models.User) error {
	db.mu.Lock()
	defer db.mu.Unlock()
	if user.ID == 0 {
		user.ID = db.nextUserID
		db.nextUserID++
		user.CreatedAt = time.Now()
	}
	user.UpdatedAt = time.Now()
	db.users[user.ID] = *user
	return nil
}

func (db *Database) DeleteUser(id uint) {
	db.mu.Lock()
	defer db.mu.Unlock()
	delete(db.users, id)
}
