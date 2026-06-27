package main

import (
	testsayhello "chapter1/internal/testSayHello"
	"fmt"

	"github.com/google/uuid"
)

func Say() {
	hello()
	creatid()
	testsayhello.Testsayhello()
}

func hello() {
	fmt.Println("Hello Word")
}

func creatid() {
	id := uuid.New()
	fmt.Println("Id :", id)
}
