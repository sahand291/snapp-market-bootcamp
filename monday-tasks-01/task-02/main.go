package main

import "fmt"

type Product struct {
	ID       int
	Name     string
	Quantity int
	Price    float64
}

func AddProduct(inventory map[int]Product, product Product) error {
	if existing, ok := inventory[product.ID]; ok {
		existing.Quantity += product.Quantity
		inventory[product.ID] = existing
		return nil
	}

	inventory[product.ID] = product
	return nil
}

func RemoveProduct(inventory map[int]Product, productID int) error {
	if _, ok := inventory[productID]; !ok {
		return fmt.Errorf("product with ID %d does not exist", productID)
	}

	delete(inventory, productID)
	return nil
}

func CheckStock(inventory map[int]Product, productID int) (int, bool) {
	product, ok := inventory[productID]
	if !ok {
		return 0, false
	}

	return product.Quantity, true
}

func CalculateTotalValue(inventory map[int]Product) float64 {
	var total float64

	for _, product := range inventory {
		total += float64(product.Quantity) * product.Price
	}

	return total
}

func main() {

	inventory := make(map[int]Product)

	AddProduct(inventory, Product{ID: 1, Name: "Apple", Quantity: 10, Price: 1.5})
	AddProduct(inventory, Product{ID: 2, Name: "Banana", Quantity: 5, Price: 0.8})
	AddProduct(inventory, Product{ID: 1, Name: "Apple", Quantity: 3, Price: 1.5})
	qty, ok := CheckStock(inventory, 1)
	fmt.Println("Apple stock:", qty, ok)

	total := CalculateTotalValue(inventory)
	fmt.Println("Total inventory value:", total)

	RemoveProduct(inventory, 2)

}
