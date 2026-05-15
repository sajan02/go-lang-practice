package main

import "fmt"

type person struct {
	firstName string
	lastName  string
	age       int
	contact
}

type contact struct {
	email   string
	zipCode int
}

func (p person) fullName() string {
	return p.firstName + " " + p.lastName
}

func (p person) isAdult() bool {
	return p.age >= 18
}

func newPerson(firstName string, lastName string, age int, email string, zipCode int) person {
	return person{
		firstName: firstName,
		lastName:  lastName,
		age:       age,
		contact: contact{
			email:   email,
			zipCode: zipCode,
		},
	}
}

func (p person) print() {
	fmt.Printf("%+v\n", p)
}

func (p *person) updateFirstName(newFirstName string) {
	(*p).firstName = newFirstName
}
