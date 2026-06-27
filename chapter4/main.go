package main

import (
	crud "chapter4/CRUD"
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	_ "github.com/lib/pq"
)

func main() {
	crud.PsqlInfo()
	app := fiber.New()

	app.Get("/products", GetProductSHandler)
	app.Get("/product/:id", GetProductHandler)
	app.Post("/product", CreateProductHandler)
	app.Put("/product/:id", UpdateProductHandler)
	app.Delete("/product/:id", DeleteProductHandler)

	app.Listen(":8080")

}

type Product struct {
	ID    int    `json:"id"`
	Name  string `json:"name"`
	Price int    `json:"price"`
}

func GetProductHandler(c *fiber.Ctx) error {
	productId, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	product, err := crud.GetProduct(productId)
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	return c.JSON(product)
}

// เรียกดูข้อมูลทั้งหมด
func GetProductSHandler(c *fiber.Ctx) error {
	Products, err := crud.GetProducts()
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	return c.JSON(Products)
}

func CreateProductHandler(c *fiber.Ctx) error {
	p := new(crud.Product)

	if err := c.BodyParser(p); err != nil {
		fmt.Println("BodyParser error:", err) // เพิ่มบรรทัดนี้
		return c.SendStatus(fiber.StatusBadRequest)
	}

	fmt.Println("Parsed product:", p) // เพิ่มบรรทัดนี้

	err := crud.CreateProduct(p)
	if err != nil {
		fmt.Println("CreateProduct error:", err) // เพิ่มบรรทัดนี้
		return c.SendStatus(fiber.StatusBadRequest)
	}

	return c.JSON(p)
}

func UpdateProductHandler(c *fiber.Ctx) error {
	productId, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}

	p := new(crud.Product)
	if err := c.BodyParser(p); err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}

	Product, err := crud.UpdateProduct(productId, p)
	if err := c.BodyParser(p); err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}

	return c.JSON(Product)
}

func DeleteProductHandler(c *fiber.Ctx) error {
	productId, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	err = crud.DeleteProduct(productId)
	if err != nil {
		return c.SendStatus(fiber.StatusBadRequest)
	}
	return c.SendStatus(fiber.StatusNoContent)
}

//connection Database Successful
// println("connection Database Successful")
//เพิ่มข้อมูล
// err = CreateProduct(&Product{Name: "Go product_2", Price: 234})
// if err != nil {
// 	log.Fatal(err)
// }
//เรียกข้อมูลมาแสดง
// Product, err := GetProduct(2)
//อัพเดทข้อมูล
// Product, err := UpdateProduct(3, &Product{Name: "XYZ", Price: 300})

// err = DeleteProduct(7)
// Products, err := GetProducts()

// if err != nil {
// 	log.Fatal(err)
// }
// fmt.Println("Delete Product Successful!")
// fmt.Println("Update product Successful !", Product)
// fmt.Println("Get Successful !")
// fmt.Println(Products)
