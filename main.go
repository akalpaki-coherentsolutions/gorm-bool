package main

import (
	"fmt"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

type Product struct {
	gorm.Model
	Name      string
	IsTaxable bool
}

func main() {
	db, err := gorm.Open(sqlite.Open("test.db"), &gorm.Config{})
	if err != nil {
		panic(err)
	}

	db.AutoMigrate(&Product{})

	if err := db.Create(&Product{Name: "test1", IsTaxable: true}).Error; err != nil {
		panic(err)
	}

	var testProduct Product
	db.First(&testProduct, 1)
	fmt.Println("PRODUCT - BEFORE EDIT")
	fmt.Printf("id: %d\n", testProduct.ID)
	fmt.Printf("name: %s\n", testProduct.Name)
	fmt.Printf("isTaxable: %t\n", testProduct.IsTaxable)

	testProduct2 := Product{
		Model: gorm.Model{
			ID: testProduct.ID,
		},
		Name:      "test2",
		IsTaxable: false,
	}
	db.Model(&Product{}).Updates(testProduct2)

	var testProduct2PostUpdate Product
	db.First(&testProduct2PostUpdate, 1)

	fmt.Println("PRODUCT - AFTER EDIT")
	fmt.Printf("id: %d\n", testProduct2PostUpdate.ID)
	fmt.Printf("name: %s\n", testProduct2PostUpdate.Name)
	fmt.Printf("isTaxable: %t\n", testProduct2PostUpdate.IsTaxable)
}
