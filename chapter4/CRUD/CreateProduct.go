package crud

// สร้่างข้อมูล
func CreateProduct(Product *Product) error {
	//INSERT INTO public.products(id, name, price, supplier_id)VALUES (?, ?, ?, ?);

	_, err := db.Exec("INSERT INTO products(name, price) VALUES ( $1 , $2);",
		Product.Name,
		Product.Price,
	)
	return err
}
