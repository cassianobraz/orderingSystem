package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
	"strings"
)

var (
	scanner  = bufio.NewScanner(os.Stdin)
	clients  []*Client
	products []*Product
	orders   []*Order
)

type Client struct {
	Name string
	Age  int
}

type Product struct {
	Name  string
	Price float64
}

type Order struct {
	Client   *Client
	Products *Product
	Quantity int
}

func newClient(name string, age int) *Client {
	return &Client{
		Name: name,
		Age:  age,
	}
}

func newProduct(name string, price float64) *Product {
	return &Product{
		Name:  name,
		Price: price,
	}
}

func newOrder(client *Client, product *Product, quantity int) *Order {
	return &Order{
		Client:   client,
		Products: product,
		Quantity: quantity,
	}
}

func readRaw(prompt string) string {
	fmt.Print(prompt)
	if scanner.Scan() {
		return strings.TrimSpace(scanner.Text())
	}
	return ""
}

func readInt(prompt string) (int, error) {
	text := readRaw(prompt)
	value, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("input invalid %q: wait number integer", text)
	}
	return value, nil
}

func readFloat(prompt string) (float64, error) {
	text := readRaw(prompt)
	text = strings.ReplaceAll(text, ",", ".")
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("input invalid %q: wait number float", text)
	}
	return value, nil
}

func createClient() {
	name := readRaw("Name the client:")
	if name == "" {
		fmt.Println("Client name cannot be empty.")
		return
	}

	age, err := readInt("Enter age the client:")
	if err != nil {
		fmt.Println("Erro: ", err)
	}

	if age <= 0 || age > 120 {
		fmt.Println("Erro: old age invalid (0-120)")
		return
	}

	client := newClient(name, age)
	clients = append(clients, client)
	fmt.Printf("Clien %q create with success!\n", client.Name)
}

func createProduct() {
	name := readRaw("Name product")
	if name == "" {
		fmt.Println("Erro: name is not empty.")
	}

	price, err := readFloat("Price the product (ex: 19.90):")
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}

	if price <= 0 {
		fmt.Println("Erro: price must be zero")
		return
	}

	product := newProduct(name, price)
	products = append(products, product)
	fmt.Printf("Product %q created with success! (R$ %.2f) \n", product.Name, product.Price)
}

func createOrder() {
	if len(clients) == 0 {
		fmt.Println("No have clients created, first created client!")
		return
	}

	if len(products) == 0 {
		fmt.Println("No have products created, first created product!")
		return
	}

	showClients()
	clientIdx, err := readInt("Select number client")
	if err != nil || clientIdx < 0 || clientIdx >= len(clients) {
		fmt.Println("Erro: index invalid client")
		return
	}

	showProducts()
	productIdx, err := readInt("Select number product")
	if err != nil || productIdx < 0 || productIdx >= len(products) {
		fmt.Println("Erro: index invalid product")
		return
	}

	quantity, err := readInt("Quantity:")
	if err != nil {
		fmt.Println("Erro:", err)
		return
	}

	if quantity <= 0 {
		fmt.Println("Erro: quantity must be more zero")
		return
	}

	order := newOrder(clients[clientIdx], products[productIdx], quantity)
	orders = append(orders, order)

	total := float64(order.Quantity) * order.Products.Price
	fmt.Printf("Order registered success! Total: R$ %.2f\n", total)
}

func showOrders() {
	if len(orders) == 0 {
		fmt.Println("nothing orders created.")
		return
	}

	fmt.Println("\n ---Orders---")

	for i, p := range orders {
		total := float64(p.Quantity) * p.Products.Price
		fmt.Printf("[%d] Client: %s | Product: %s | Qtd %d | Total: R$ %.2f \n",
			i+1, p.Client.Name, p.Products.Name, p.Quantity, total)
	}
}

func showClients() {
	fmt.Println("\n registered clients")

	for i, c := range clients {
		fmt.Printf(" [%d] %s (Age: %d) \n", i, c.Name, c.Age)
	}
}

func showProducts() {
	fmt.Println("\n registered products")

	for i, p := range products {
		fmt.Printf(" [%d] %s - R$ %.2f\n", i, p.Name, p.Price)
	}
}

func main() {
	fmt.Println("Welcome ordering system!")

	for {
		fmt.Println("\n --Menu--")
		fmt.Println("1. Create Client")
		fmt.Println("2. Create Product")
		fmt.Println("3. Create Order")
		fmt.Println("4. Show Order")
		fmt.Println("5. Exit")

		option, err := readInt("Enter the desired option:")
		if err != nil {
			fmt.Println("invalid option", err)
			continue
		}

		switch option {
		case 1:
			createClient()
		case 2:
			createProduct()
		case 3:
			createOrder()
		case 4:
			showOrders()
		case 5:
			fmt.Println("Exiting system...")
			return
		default:
			fmt.Println("Invalid option. Please try again.")
		}
	}
}
