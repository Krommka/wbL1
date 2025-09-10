package action

import "wb_l1/L1_1/human"

type Action struct {
	*human.Human
}

func NewAction(human *human.Human) *Action {
	return &Action{
		human,
	}
}
func (a *Action) DoAction() {
	a.SayHello()
}
func (a *Action) HumanID() string {
	return a.ID()
}
