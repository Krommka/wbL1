package main

import (
	"fmt"
	"math/rand"
)

func main() {
	var db DB
	adapter := NewAdapter(&db)
	client := NewClient(adapter)

	client.DoWork()

}

type DB struct{}

func (db *DB) Query() (string, error) {
	ErrorRandomizer := rand.Intn(2)
	if ErrorRandomizer == 1 {
		return "", fmt.Errorf("data not found")
	}
	return "Something from database", nil

}

type StringGetter interface {
	Get() string
}
type Client struct {
	getter StringGetter
}

func NewClient(getter StringGetter) *Client {
	return &Client{getter: getter}
}

func (c *Client) DoWork() {
	fmt.Println(c.getter.Get())
}

type Adapter struct {
	db *DB
}

func NewAdapter(db *DB) *Adapter {
	return &Adapter{db: db}
}

func (adapter *Adapter) Get() string {
	value, err := adapter.db.Query()
	if err != nil {
		return "error: " + err.Error()
	}
	return value
}
