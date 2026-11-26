// Package store 是共享代码：放在 api/ 之外的 internal/ 包中，不生成路由。
// 不要用 api/_shared.go 存放共享代码，Go 工具链会忽略 _ 开头的文件。
package store

import "sync"

type User struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type Order struct {
	ID     string `json:"id"`
	UserID string `json:"user_id"`
	Amount int    `json:"amount"`
}

var (
	mu     sync.Mutex
	users  = []User{{ID: "1", Name: "alice"}, {ID: "2", Name: "bob"}}
	orders []Order
)

func Users() []User {
	mu.Lock()
	defer mu.Unlock()
	return append([]User(nil), users...)
}

func CreateOrder(o Order) Order {
	mu.Lock()
	defer mu.Unlock()
	orders = append(orders, o)
	return o
}
