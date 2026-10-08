// Command seed populates the database idempotently: admin, demo users and
// categories (upsert by email / slug). Listings are seeded by seedListings
// (cmd/seed/listings.go).
package main

import (
	"errors"
	"log"

	"gorm.io/gorm"

	"sevinde/internal/auth"
	"sevinde/internal/config"
	"sevinde/internal/db"
	"sevinde/internal/models"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	gdb, err := db.Open(cfg)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.AutoMigrate(gdb); err != nil {
		log.Fatal(err)
	}
	if err := Run(gdb, cfg); err != nil {
		log.Fatal(err)
	}
	log.Println("seed: done")
}

// Run executes every seed step.
func Run(gdb *gorm.DB, cfg *config.Config) error {
	users, err := seedUsers(gdb)
	if err != nil {
		return err
	}
	log.Printf("seed: %d users", len(users))
	n, err := seedCategories(gdb)
	if err != nil {
		return err
	}
	log.Printf("seed: %d categories", n)
	return seedListings(gdb, cfg, users)
}

type demoUser struct {
	Email, Name, Password, Role, Phone, Area, Bio string
	Lat, Lng                                      float64
}

var demoUsers = []demoUser{
	{"admin@sevinde.ro", "Administrator SeVinde", "Admin123!", models.RoleAdmin, "0740000000", "Centru", "Contul de administrare SeVinde.", 46.7700, 23.5900},
	{"ioana@sevinde.ro", "Ioana Pop", "Parola123!", models.RoleUser, "0740111222", "Gheorgheni", "Vând lucruri bine păstrate, răspund repede.", 46.7660, 23.6280},
	{"radu@sevinde.ro", "Radu Ionescu", "Parola123!", models.RoleUser, "0740222333", "Mărăști", "Pasionat de biciclete și electronice.", 46.7781, 23.6146},
	{"andrei@sevinde.ro", "Andrei Muntean", "Parola123!", models.RoleUser, "0740333444", "Mănăștur", "", 46.7590, 23.5560},
	{"ana@sevinde.ro", "Ana Moldovan", "Parola123!", models.RoleUser, "0740444555", "Zorilor", "Mobilier și decorațiuni.", 46.7550, 23.5800},
	{"mihai@sevinde.ro", "Mihai Rus", "Parola123!", models.RoleUser, "0740555666", "Grigorescu", "", 46.7720, 23.5560},
	{"elena@sevinde.ro", "Elena Câmpean", "Parola123!", models.RoleUser, "0740666777", "Bună Ziua", "Haine și accesorii pentru copii.", 46.7450, 23.6050},
}

// seedUsers upserts the admin and demo users by email. Returns them keyed by
// the email local part ("admin", "ioana", ...).
func seedUsers(gdb *gorm.DB) (map[string]models.User, error) {
	out := map[string]models.User{}
	for _, d := range demoUsers {
		hash, err := auth.HashPassword(d.Password)
		if err != nil {
			return nil, err
		}
		lat, lng := d.Lat, d.Lng
		var u models.User
		err = gdb.Unscoped().Where("email = ?", d.Email).First(&u).Error
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, err
		}
		u.Email = d.Email
		u.Name = d.Name
		u.PasswordHash = hash
		u.Role = d.Role
		u.Status = models.UserStatusActive
		u.Phone = d.Phone
		u.City = "Cluj-Napoca"
		u.Bio = d.Bio
		u.Lat, u.Lng = &lat, &lng
		u.EmailVerified = true
		u.PhoneVerified = d.Role == models.RoleUser
		u.DeletedAt = gorm.DeletedAt{}
		if err := gdb.Unscoped().Save(&u).Error; err != nil {
			return nil, err
		}
		key := d.Email[:len(d.Email)-len("@sevinde.ro")]
		out[key] = u
	}
	return out, nil
}

type catSeed struct {
	Name, Slug, Icon string
	Children         [][2]string // {name, slug}
}

// Root categories with the SVG path icons from design/TarabaModern.dc.html (CATS).
var categorySeeds = []catSeed{
	{"Auto", "auto", "M5 16l1.5-5h11l1.5 5M4 16h16v3H4zM7 19v1M17 19v1", [][2]string{
		{"Autoturisme", "autoturisme"}, {"Motociclete și scutere", "motociclete"}, {"Piese auto", "piese-auto"},
		{"Anvelope și jante", "anvelope-jante"}, {"Biciclete", "biciclete"},
	}},
	{"Imobiliare", "imobiliare", "M5 21V5h9v16M14 9h5v12M8 9h3M8 13h3M8 17h3", [][2]string{
		{"Apartamente de vânzare", "apartamente-vanzare"}, {"Apartamente de închiriat", "apartamente-inchiriat"},
		{"Case", "case"}, {"Terenuri", "terenuri"}, {"Spații comerciale", "spatii-comerciale"},
	}},
	{"Electronice", "electronice", "M9 3h6a2 2 0 0 1 2 2v14a2 2 0 0 1-2 2H9a2 2 0 0 1-2-2V5a2 2 0 0 1 2-2zM11 18h2", [][2]string{
		{"Telefoane", "telefoane"}, {"Laptopuri și calculatoare", "laptopuri"}, {"TV și audio", "tv-audio"},
		{"Foto și video", "foto-video"}, {"Console și jocuri", "console-jocuri"}, {"Electrocasnice", "electrocasnice"},
	}},
	{"Casă & grădină", "casa-gradina", "M4 11v6h16v-6M6 11V8h12v3M6 17v2M18 17v2", [][2]string{
		{"Mobilier", "mobilier"}, {"Decorațiuni", "decoratiuni"}, {"Grădină", "gradina"},
		{"Unelte", "unelte"}, {"Bucătărie", "bucatarie"},
	}},
	{"Modă", "moda", "M8 4l-4 3 2 3 2-1v11h8V9l2 1 2-3-4-3-2 2h-4z", [][2]string{
		{"Haine damă", "haine-dama"}, {"Haine bărbați", "haine-barbati"}, {"Încălțăminte", "incaltaminte"},
		{"Accesorii și bijuterii", "accesorii-bijuterii"}, {"Copii", "moda-copii"},
	}},
	{"Sport & hobby", "sport-hobby", "M12 4a8 8 0 1 0 0 16a8 8 0 1 0 0-16M4 12h16M12 4c3 3 3 13 0 16M12 4c-3 3-3 13 0 16", [][2]string{
		{"Ciclism", "ciclism"}, {"Fitness", "fitness"}, {"Camping și drumeții", "camping-drumetii"},
		{"Instrumente muzicale", "instrumente-muzicale"}, {"Cărți", "carti"}, {"Colecții", "colectii"},
	}},
	{"Locuri de muncă", "locuri-de-munca", "M4 7h16v12H4zM9 7V5h6v2M4 12h16", [][2]string{
		{"IT și telecomunicații", "joburi-it"}, {"Vânzări", "joburi-vanzari"}, {"Construcții", "joburi-constructii"},
		{"HoReCa", "joburi-horeca"}, {"Part-time", "joburi-part-time"},
	}},
	{"Servicii", "servicii", "M14 6a4 4 0 0 0 5 5l-8 8-3-3 8-8a4 4 0 0 1-2-2z", [][2]string{
		{"Reparații", "reparatii"}, {"Transport și mutări", "transport-mutari"}, {"Curățenie", "curatenie"},
		{"Meditații", "meditatii"}, {"Evenimente", "evenimente"},
	}},
}

// seedCategories upserts the category tree by slug. Returns the number of categories.
func seedCategories(gdb *gorm.DB) (int, error) {
	n := 0
	for i, root := range categorySeeds {
		r, err := upsertCategory(gdb, nil, root.Name, root.Slug, root.Icon, (i+1)*10)
		if err != nil {
			return n, err
		}
		n++
		for j, ch := range root.Children {
			pid := r.ID
			if _, err := upsertCategory(gdb, &pid, ch[0], ch[1], "", (j+1)*10); err != nil {
				return n, err
			}
			n++
		}
	}
	return n, nil
}

func upsertCategory(gdb *gorm.DB, parentID *uint, name, slug, icon string, sort int) (models.Category, error) {
	var c models.Category
	err := gdb.Where("slug = ?", slug).First(&c).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return c, err
	}
	c.Slug, c.Name, c.Icon, c.SortOrder, c.ParentID, c.IsActive = slug, name, icon, sort, parentID, true
	return c, gdb.Save(&c).Error
}
