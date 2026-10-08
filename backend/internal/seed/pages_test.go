package seed

import (
	"path/filepath"
	"strings"
	"testing"

	"sevinde/internal/config"
	"sevinde/internal/db"
	"sevinde/internal/models"
)

func TestSeedPagesIdempotentKeepsEdits(t *testing.T) {
	cfg := &config.Config{DBDriver: "sqlite", DBDSN: filepath.Join(t.TempDir(), "pages.db")}
	gdb, err := db.Open(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(gdb); err != nil {
		t.Fatal(err)
	}
	n, err := seedPages(gdb)
	if err != nil || n != 4 {
		t.Fatalf("first run: n=%d err=%v", n, err)
	}
	var pages []models.Page
	gdb.Order("sort_order").Find(&pages)
	want := []string{"terms", "privacy", "help", "about"}
	for i, p := range pages {
		if p.Slug != want[i] || !p.IsPublished || len(p.Body) < 1500 || !strings.HasPrefix(p.Body, "# ") {
			t.Fatalf("page %d: slug=%s published=%v len=%d", i, p.Slug, p.IsPublished, len(p.Body))
		}
	}
	if !strings.Contains(pages[1].Body, "GDPR") || !strings.Contains(pages[0].Body, "GDPR") {
		t.Fatal("terms/privacy must reference GDPR")
	}
	gdb.Model(&models.Page{}).Where("slug = ?", "about").Update("title", "Despre noi (editat)")
	if n, err := seedPages(gdb); err != nil || n != 0 {
		t.Fatalf("second run: n=%d err=%v", n, err)
	}
	var about models.Page
	gdb.Where("slug = ?", "about").First(&about)
	var cnt int64
	gdb.Model(&models.Page{}).Count(&cnt)
	if about.Title != "Despre noi (editat)" || cnt != 4 {
		t.Fatalf("edits lost or duplicates: %q %d", about.Title, cnt)
	}
}
