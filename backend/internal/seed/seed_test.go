package seed

import (
	"path/filepath"
	"testing"

	"sevinde/internal/config"
	"sevinde/internal/db"
	"sevinde/internal/models"
)

// TestRunIdempotent seeds a fresh SQLite database twice (SEED_ON_START runs
// the seed on every server start, so it must not duplicate rows).
func TestRunIdempotent(t *testing.T) {
	dir := t.TempDir()
	cfg := &config.Config{DBDriver: "sqlite", DBDSN: filepath.Join(dir, "seed.db"), UploadDir: filepath.Join(dir, "uploads"),
		PublicBaseURL: "http://localhost:8080"}
	gdb, err := db.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(gdb); err != nil {
		t.Fatal(err)
	}
	counts := func() (users, listings int64) {
		gdb.Model(&models.User{}).Count(&users)
		gdb.Model(&models.Listing{}).Count(&listings)
		return
	}
	if err := Run(gdb, cfg); err != nil {
		t.Fatal(err)
	}
	u1, l1 := counts()
	if u1 == 0 || l1 == 0 {
		t.Fatalf("nothing seeded: users=%d listings=%d", u1, l1)
	}
	if err := Run(gdb, cfg); err != nil {
		t.Fatal(err)
	}
	if u2, l2 := counts(); u2 != u1 || l2 != l1 {
		t.Fatalf("seed not idempotent: users %d→%d, listings %d→%d", u1, u2, l1, l2)
	}
	var admin models.User
	if err := gdb.Where("email = ?", "admin@sevinde.ro").First(&admin).Error; err != nil || admin.Role != models.RoleAdmin {
		t.Fatalf("admin = %+v err = %v", admin, err)
	}
}
