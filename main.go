package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/joho/godotenv"
)

type Product struct {
	ID    int
	Name  string
	Price float64
}

func main() {
	// 1. Define Optional Flag 🚩
	cleanup := flag.Bool("delete", false, "Delete all records after demo")
	flag.Parse()

	// 2. Load Env 📄
	if err := godotenv.Load(); err != nil {
		log.Fatal("❌ Error loading .env file")
	}

	dsn := fmt.Sprintf("postgres://%s:%s@%s:%s/%s",
		os.Getenv("DB_USER"), os.Getenv("DB_PASSWORD"),
		os.Getenv("DB_HOST"), os.Getenv("DB_PORT"), os.Getenv("DB_NAME"))

	ctx := context.Background()
	db, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatal("❌ Connection failed:", err)
	}
	defer db.Close()

	// --- 🚀 START ---
	fmt.Println("🚀 --- STARTING AUTOMATED CRUD DEMO --- 🚀")
	time.Sleep(1 * time.Second)

	// Setup Table
	db.Exec(ctx, "DROP TABLE IF EXISTS products")
	db.Exec(ctx, "CREATE TABLE products (id SERIAL PRIMARY KEY, name TEXT, price NUMERIC)")
	fmt.Println("✅ Table 'products' initialized.")
	time.Sleep(2 * time.Second)

	// --- Step 1: CREATE ---
	fmt.Println("\nStep 1: Creating products... 🆕")
	var id1, id2 int
	db.QueryRow(ctx, "INSERT INTO products (name, price) VALUES ($1, $2) RETURNING id", "Mechanical Keyboard", 120.50).Scan(&id1)
	db.QueryRow(ctx, "INSERT INTO products (name, price) VALUES ($1, $2) RETURNING id", "Gaming Mouse", 50.00).Scan(&id2)
	fmt.Printf("✔ Inserted: Keyboard (ID: %d) and Mouse (ID: %d)\n", id1, id2)
	time.Sleep(2 * time.Second)

	// --- Step 2: READ ---
	fmt.Println("\nStep 2: Reading from database... 🔍")
	rows, _ := db.Query(ctx, "SELECT id, name, price FROM products")
	for rows.Next() {
		var p Product
		rows.Scan(&p.ID, &p.Name, &p.Price)
		fmt.Printf("📦 Found: ID %d | %s | $%.2f\n", p.ID, p.Name, p.Price)
	}
	time.Sleep(2 * time.Second)

	// --- Step 3: UPDATE ---
	fmt.Printf("\nStep 3: Updating price for ID %d ... 🔄\n", id1)
	db.Exec(ctx, "UPDATE products SET price = $1 WHERE id = $2", 99.99, id1)
	fmt.Println("✔ Price updated to $99.99 successfully!")
	time.Sleep(2 * time.Second)

	// --- Step 4: DELETE ---
	fmt.Printf("\nStep 4: Deleting Mouse (ID %d )... ❌\n", id2)
	db.Exec(ctx, "DELETE FROM products WHERE id = $1", id2)
	fmt.Println("✔ Mouse removed from inventory.")
	time.Sleep(2 * time.Second)

	// --- Step 5: FINAL READ ---
	fmt.Println("\nStep 5: Final Database State... 📋")
	rowsFinal, _ := db.Query(ctx, "SELECT id, name, price FROM products")
	count := 0
	for rowsFinal.Next() {
		var p Product
		rowsFinal.Scan(&p.ID, &p.Name, &p.Price)
		fmt.Printf("📦 Remaining Product: %s ($%.2f)\n", p.Name, p.Price)
		count++
	}
	if count == 0 {
		fmt.Println("Empty set.")
	}
	time.Sleep(1 * time.Second)

	// Optional Cleanup Flag 🧼
	if *cleanup {
		db.Exec(ctx, "DELETE FROM products")
		fmt.Println("\n🧹 Flag detected: All records cleared from database.")
	}

	fmt.Println("\n🏁 --- DEMO COMPLETE --- 🏁")
}
