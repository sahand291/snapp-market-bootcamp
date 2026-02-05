package main

import "fmt"

type OrderItem struct {
	ProductID int
	Quantity  int
	Price     float64
}

type Order struct {
	ID       int
	Items    []OrderItem
	Discount float64 // Discount percentage (0-100)
	Total    float64
	Status   string // "pending", "processing", "completed", "cancelled"
}

type DiscountRule struct {
	MinAmount       float64
	DiscountPercent float64
	Description     string
}

func CalculateSubtotal(order Order) float64 {
	var subtotal float64
	for _, orderItem := range order.Items {
		subtotal += (orderItem.Price * float64(orderItem.Quantity))
	}

	return subtotal
}

func ApplyDiscountRules(order Order, rules []DiscountRule) Order {
	// Write your code here
	order.Total = CalculateSubtotal(order)

	if order.Total < rules[0].MinAmount {
		return order
	} else {
		for i := len(rules) - 1; i >= 0; i-- {
			if rules[i].MinAmount < order.Total {
				order.Discount = (rules[i].DiscountPercent / 100) * order.Total
				order.Total = order.Total - order.Discount
				break
			}
		}

	}

	return order
}

func ProcessOrders(orders []Order, rules []DiscountRule) []Order {
	// If order total is less than 0, set status to "cancelled"

	for i, order := range orders {
		orders[i].Status = "proccessing"
		orders[i] = ApplyDiscountRules(orders[i], rules)
		orders[i].Status = "completed"
		if order.Total < 0 {
			orders[i].Status = "cancelled"
		}
	}

	return orders
}

func FilterOrdersByStatus(orders []Order, status string) []Order {
	var result []Order

	for _, order := range orders {
		if order.Status == status {
			result = append(result, order)
		}
	}

	return result
}

// Calculate order statistics
func CalculateOrderStatistics(orders []Order) map[string]interface{} {
	totalOrders := len(orders)
	var totalRevenue float64
	var completedOrders int
	var totalDiscount float64

	for _, order := range orders {
		totalRevenue += order.Total
		totalDiscount += order.Discount

		if order.Status == "completed" {
			completedOrders++
		}
	}

	var averageOrderValue float64
	if totalOrders > 0 {
		averageOrderValue = totalRevenue / float64(totalOrders)
	}

	return map[string]interface{}{
		"total_orders":        totalOrders,
		"total_revenue":       totalRevenue,
		"average_order_value": averageOrderValue,
		"completed_orders":    completedOrders,
		"total_discount":      totalDiscount,
	}
}

func main() {
	rules := []DiscountRule{
		{MinAmount: 100.0, DiscountPercent: 5.0, Description: "5% off for orders over $100"},
		{MinAmount: 500.0, DiscountPercent: 10.0, Description: "10% off for orders over $500"},
		{MinAmount: 1000.0, DiscountPercent: 15.0, Description: "15% off for orders over $1000"},
	}

	orders := []Order{
		{
			ID: 1,
			Items: []OrderItem{
				{ProductID: 1, Quantity: 2, Price: 50.0},
				{ProductID: 2, Quantity: 1, Price: 30.0},
			},
			Status: "pending",
		},
		{
			ID: 2,
			Items: []OrderItem{
				{ProductID: 3, Quantity: 10, Price: 100.0},
			},
			Status: "pending",
		},
	}

	processedOrders := ProcessOrders(orders, rules)
	fmt.Printf("%+v\n", processedOrders)

	completedOrders := FilterOrdersByStatus(processedOrders, "completed")
	fmt.Printf("%+v\n", completedOrders)

	stats := CalculateOrderStatistics(processedOrders)
	fmt.Printf("%+v\n", stats)

}
