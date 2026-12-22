// Backend: Go (net/http) + PostgreSQL (pgx)
// API:
//
//	GET  /api/health   ตรวจว่า server ทำงาน
//	GET  /api/items    รายการทั้งหมด
//	POST /api/items    เพิ่มรายการ {"name": "..."}
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	// ค่าตั้งค่าอ่านจาก environment variable (ไม่เขียนตายตัวในโค้ด)
	dbURL := getenv("DATABASE_URL", "postgres://app:change-me@localhost:5432/app?sslmode=disable")
	port := getenv("PORT", "8000")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	pool, err := connectWithRetry(ctx, dbURL)
	if err != nil {
		log.Fatalf("ต่อฐานข้อมูลไม่ได้: %v", err)
	}
	defer pool.Close()

	store := &PGStore{Pool: pool}
	if err := store.Migrate(ctx); err != nil {
		log.Fatalf("สร้างตารางไม่ได้: %v", err)
	}

	// listen ที่ 0.0.0.0 เพื่อให้เรียกจากนอก container ได้
	addr := "0.0.0.0:" + port
	log.Printf("backend เริ่มทำงานที่ %s", addr)
	log.Fatal(http.ListenAndServe(addr, NewServer(store)))
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

// ฐานข้อมูลอาจเปิดช้ากว่า backend เล็กน้อย จึงลองต่อซ้ำจนกว่าจะหมดเวลา
func connectWithRetry(ctx context.Context, url string) (*pgxpool.Pool, error) {
	for {
		pool, err := pgxpool.New(ctx, url)
		if err == nil {
			if err = pool.Ping(ctx); err == nil {
				return pool, nil
			}
			pool.Close()
		}
		log.Printf("รอฐานข้อมูล... (%v)", err)
		select {
		case <-ctx.Done():
			return nil, err
		case <-time.After(2 * time.Second):
		}
	}
}
