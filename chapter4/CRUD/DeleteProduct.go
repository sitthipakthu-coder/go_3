package crud

func DeleteProduct(id int) error {

	_, err := db.Exec("DELETE FROM products WHERE id = $1",
		id,
	)
	return err

}
