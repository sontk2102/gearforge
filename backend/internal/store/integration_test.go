package store

import (
	"context"
	"fmt"
	"os"
	"sync"
	"testing"
	"time"
)

// Integration tests run against a real PostgreSQL when DATABASE_URL_TEST is
// set (a dedicated test database: they migrate + seed demo data).
// Without it they skip, so `go test ./...` stays green on dev machines.

func testStore(t *testing.T) *Store {
	t.Helper()
	url := os.Getenv("DATABASE_URL_TEST")
	if url == "" {
		t.Skip("DATABASE_URL_TEST not set; skipping integration test")
	}
	ctx := context.Background()
	st, err := New(ctx, url)
	if err != nil {
		t.Fatalf("connect test db: %v", err)
	}
	dir, err := FindMigrationsDir(os.Getenv("MIGRATIONS_DIR"))
	if err != nil {
		// tests run from package dir
		dir = "../../migrations"
	}
	if err := st.Migrate(ctx, dir); err != nil {
		t.Fatalf("migrate: %v", err)
	}
	if err := st.SeedDemo(ctx); err != nil {
		t.Fatalf("seed: %v", err)
	}
	return st
}

func makeVariant(t *testing.T, st *Store, stock int, price int64) int64 {
	t.Helper()
	suffix := fmt.Sprint(time.Now().UnixNano())
	p, err := st.CreateProduct(context.Background(), ProductInput{
		Name: "Test Mouse " + suffix, Brand: "TestLab", CategorySlug: "chuot",
		Description: "integration test product", SuitableFor: "fps",
		Variants: []VariantInput{{SKU: "TEST-" + suffix, Name: "Đen", Price: &price, StockOnHand: &stock}},
	})
	if err != nil {
		t.Fatalf("create product: %v", err)
	}
	if len(p.Variants) == 0 {
		t.Fatal("no variant created")
	}
	return p.Variants[0].ID
}

func orderInput(variantID int64, qty int, key string) PlaceOrderInput {
	return PlaceOrderInput{
		Items: map[int64]int{variantID: qty}, CustomerName: "Test", CustomerPhone: "0901234567",
		ShippingAddress: "1 Test Street", PaymentMethod: "cod", IdempotencyKey: key,
	}
}

func TestIntegrationConcurrentCheckoutLastItem(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	variantID := makeVariant(t, st, 1, 500000)

	var wg sync.WaitGroup
	results := make([]error, 2)
	codes := make([]string, 2)
	for i := 0; i < 2; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			order, _, err := st.PlaceOrder(ctx, orderInput(variantID, 1, fmt.Sprintf("conc-%d-%d", variantID, i)))
			results[i] = err
			codes[i] = order.Code
		}(i)
	}
	wg.Wait()
	success := 0
	for _, err := range results {
		if err == nil {
			success++
		}
	}
	if success != 1 {
		t.Fatalf("exactly one checkout must win the last item, got %d (errs=%v codes=%v)", success, results, codes)
	}
	var onHand, reserved int
	if err := st.Pool.QueryRow(ctx, `SELECT stock_on_hand, stock_reserved FROM product_variants WHERE id=$1`, variantID).
		Scan(&onHand, &reserved); err != nil {
		t.Fatal(err)
	}
	if onHand != 1 || reserved != 1 {
		t.Fatalf("expected on_hand=1 reserved=1, got %d/%d", onHand, reserved)
	}
}

func TestIntegrationCheckoutIdempotency(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	variantID := makeVariant(t, st, 5, 400000)
	key := fmt.Sprintf("idem-%d", variantID)

	first, existed, err := st.PlaceOrder(ctx, orderInput(variantID, 2, key))
	if err != nil || existed {
		t.Fatalf("first order: err=%v existed=%v", err, existed)
	}
	second, existed, err := st.PlaceOrder(ctx, orderInput(variantID, 2, key))
	if err != nil {
		t.Fatalf("second order: %v", err)
	}
	if !existed || second.Code != first.Code {
		t.Fatalf("same key must return same order: %s vs %s existed=%v", first.Code, second.Code, existed)
	}
	var reserved int
	if err := st.Pool.QueryRow(ctx, `SELECT stock_reserved FROM product_variants WHERE id=$1`, variantID).Scan(&reserved); err != nil {
		t.Fatal(err)
	}
	if reserved != 2 {
		t.Fatalf("stock must be reserved once (2), got %d", reserved)
	}
}

func TestIntegrationCancelRestoresOnce(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	variantID := makeVariant(t, st, 3, 600000)

	// Unique voucher for this test.
	code := fmt.Sprintf("TEST%d", time.Now().UnixNano()%100000000)
	if _, err := st.Pool.Exec(ctx, `INSERT INTO vouchers(code,description,type,value,min_order,usage_limit)
		VALUES($1,'test','percent',10,0,10)`, code); err != nil {
		t.Fatal(err)
	}
	in := orderInput(variantID, 2, fmt.Sprintf("cancel-%d", variantID))
	in.VoucherCode = code
	order, _, err := st.PlaceOrder(ctx, in)
	if err != nil {
		t.Fatalf("place order: %v", err)
	}
	if order.VoucherDiscount != 120000 {
		t.Fatalf("expected voucher discount 120000, got %d", order.VoucherDiscount)
	}
	var reserved, used int
	_ = st.Pool.QueryRow(ctx, `SELECT stock_reserved FROM product_variants WHERE id=$1`, variantID).Scan(&reserved)
	_ = st.Pool.QueryRow(ctx, `SELECT used_count FROM vouchers WHERE code=$1`, code).Scan(&used)
	if reserved != 2 || used != 1 {
		t.Fatalf("after order reserved=%d used=%d, want 2/1", reserved, used)
	}

	if _, err := st.CancelOrder(ctx, order.Code, "test", "hủy test"); err != nil {
		t.Fatalf("cancel: %v", err)
	}
	// Second cancel: idempotent, no double restore.
	again, err := st.CancelOrder(ctx, order.Code, "test", "hủy lại")
	if err != nil {
		t.Fatalf("second cancel must be idempotent: %v", err)
	}
	if again.Status != "cancelled" {
		t.Fatalf("status %s", again.Status)
	}
	_ = st.Pool.QueryRow(ctx, `SELECT stock_reserved FROM product_variants WHERE id=$1`, variantID).Scan(&reserved)
	_ = st.Pool.QueryRow(ctx, `SELECT used_count FROM vouchers WHERE code=$1`, code).Scan(&used)
	if reserved != 0 || used != 0 {
		t.Fatalf("after double cancel reserved=%d used=%d, want 0/0 (restored exactly once)", reserved, used)
	}
}

func TestIntegrationReviewRequiresDeliveredOrder(t *testing.T) {
	st := testStore(t)
	ctx := context.Background()
	variantID := makeVariant(t, st, 5, 300000)
	var productID int64
	if err := st.Pool.QueryRow(ctx, `SELECT product_id FROM product_variants WHERE id=$1`, variantID).Scan(&productID); err != nil {
		t.Fatal(err)
	}
	customer, err := st.GetUserByEmail(ctx, "customer@gearforge.local")
	if err != nil {
		t.Fatal(err)
	}
	in := orderInput(variantID, 1, fmt.Sprintf("review-%d", variantID))
	in.UserID = &customer.ID
	order, _, err := st.PlaceOrder(ctx, in)
	if err != nil {
		t.Fatal(err)
	}
	// Not delivered yet -> rejected.
	if _, err := st.CreateReview(ctx, customer.ID, productID, order.Code, 0, 5, "Tốt", "Sản phẩm tốt"); err == nil {
		t.Fatal("review before delivery must be rejected")
	}
	for _, status := range []string{"packing", "shipping", "delivered"} {
		if _, err := st.ChangeOrderStatus(ctx, order.Code, status, "test", "", false); err != nil {
			t.Fatalf("status %s: %v", status, err)
		}
	}
	review, err := st.CreateReview(ctx, customer.ID, productID, order.Code, 0, 5, "Tốt", "Sản phẩm tốt")
	if err != nil {
		t.Fatalf("review after delivery: %v", err)
	}
	if review.Status != "pending" {
		t.Fatalf("review must start pending, got %s", review.Status)
	}
}
