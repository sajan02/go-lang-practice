package main

func main() {
	p1 := newPerson("Sajan", "Kashi", 30, "sajan.kashi@example.com", 12345)
	println(p1.fullName())
	println(p1.isAdult())
	p1.print()
	// & operator is used to get the address of the variable
	// * operator is used to dereference the pointer and get the value
	// pointerToP1 := &p1 // passing the pointer to p1
	p1.updateFirstName("Vishal")
	p1.print()
}
