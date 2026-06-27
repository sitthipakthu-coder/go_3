package crud

// เรียกข้อมูล
func GetProduct(id int) (Product, error) {
	var p Product
	row := db.QueryRow("SELECT id,name,price FROM products WHERE id=$1", id)

	err := row.Scan(&p.ID, &p.Name, &p.Price)

	if err != nil {
		return Product{}, err
	}

	return p, nil
}
