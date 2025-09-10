package human

import (
	"fmt"
	"github.com/google/uuid"
)

type Human struct {
	FirstName string
	LastName  string
	Age       int
	id        string
}

func NewHuman(firstName string, lastName string, age int) *Human {
	id := uuid.NewString()

	return &Human{
		FirstName: firstName,
		LastName:  lastName,
		Age:       age,
		id:        id,
	}
}

func (h *Human) SayHello() {
	fmt.Printf("Hi, my name is %s %s and I am %d years old.\n", h.FirstName, h.LastName, h.Age)
}

func (h *Human) ID() string {
	return h.id
}
