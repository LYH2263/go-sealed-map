package sealedmap_test
import ("testing"; "github.com/LYH2263/go-sealed-map/internal/sealedmap")
func TestPutAfterSeal(t *testing.T) {
	m := sealedmap.New()
	m.Seal()
	if err := m.Put("k", "v"); err != sealedmap.ErrSealed { t.Fatalf("err=%v", err) }
}
