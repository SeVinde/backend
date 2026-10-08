package seed

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"log"
	"time"
	"unicode/utf8"

	"gorm.io/gorm"

	"sevinde/internal/config"
	"sevinde/internal/models"
	"sevinde/internal/storage"
)

// Placeholder photo tints (design tokens, light palette).
var seedTints = []color.RGBA{
	{0xDC, 0xE5, 0xDE, 0xFF},
	{0xD3, 0xDD, 0xD6, 0xFF},
	{0xE1, 0xE6, 0xDF, 0xFF},
	{0xD6, 0xE0, 0xDA, 0xFF},
}

// Cluj-Napoca neighbourhoods with approximate centers.
var seedAreas = map[string][2]float64{
	"Gheorgheni":      {46.7660, 23.6280},
	"Mărăști":         {46.7781, 23.6146},
	"Zorilor":         {46.7550, 23.5800},
	"Centru":          {46.7700, 23.5900},
	"Mănăștur":        {46.7590, 23.5560},
	"Andrei Mureșanu": {46.7760, 23.6040},
	"Grigorescu":      {46.7720, 23.5560},
	"Bună Ziua":       {46.7450, 23.6050},
	"Iris":            {46.7930, 23.6010},
	"Someșeni":        {46.7820, 23.6600},
	"Între Lacuri":    {46.7800, 23.6250},
	"Gruia":           {46.7790, 23.5800},
}

type seedListing struct {
	Ref, Title, Desc, Cat, Cond, User, Area, Status, Buyer, Currency string
	Price                                                            float64
	Offers, Promo                                                    bool
	Views, Images, Tint                                              int
	HoursAgo                                                         float64
	Specs                                                            [][2]string
}

// The first six come from design/TarabaModern.dc.html (const L).
var seedListingsData = []seedListing{
	{Ref: "SV-4821093", Title: "Bicicletă de oraș Pegas, cadru 52", Cat: "ciclism", Cond: models.ConditionUsed, User: "ioana", Area: "Gheorgheni",
		Price: 850, Offers: true, Promo: true, Views: 312, Images: 3, Tint: 0, HoursAgo: 3,
		Desc:  "Folosită două sezoane, revizie făcută în august. Schimbătoare Shimano, coș față inclus. Se poate testa înainte de cumpărare.",
		Specs: [][2]string{{"Marcă", "Pegas"}, {"Mărime cadru", "52 cm"}, {"Roți", "28\""}, {"Viteze", "7"}, {"An fabricație", "2022"}}},
	{Ref: "SV-4819554", Title: "Canapea extensibilă, 3 locuri, gri", Cat: "mobilier", Cond: models.ConditionLikeNew, User: "ana", Area: "Mărăști",
		Price: 1200, Offers: true, Views: 188, Images: 2, Tint: 1, HoursAgo: 20,
		Desc:  "Cumpărată acum un an, folosită rar. Ridicare de la etajul 2, fără lift.",
		Specs: [][2]string{{"Dimensiuni", "220 × 95 cm"}, {"Material", "Textil"}, {"Extensibilă", "Da, 140 × 200 cm"}, {"Culoare", "Gri"}}},
	{Ref: "SV-4822310", Title: "iPhone 13, 128 GB, baterie 89%", Cat: "telefoane", Cond: models.ConditionUsed, User: "radu", Area: "Zorilor",
		Price: 2100, Offers: true, Views: 540, Images: 3, Tint: 2, HoursAgo: 5,
		Desc:  "Fără zgârieturi pe ecran, a stat permanent în husă. Factură disponibilă.",
		Specs: [][2]string{{"Memorie", "128 GB"}, {"Stare baterie", "89%"}, {"Culoare", "Negru"}, {"Rețea", "Liber"}, {"Accesorii", "Cutie, cablu, factură"}}},
	{Ref: "SV-4822047", Title: "Aparat foto Canon AE-1 cu obiectiv 50mm", Cat: "foto-video", Cond: models.ConditionUsed, User: "radu", Area: "Centru",
		Price: 690, Views: 96, Images: 2, Tint: 3, HoursAgo: 4,
		Desc:  "Funcțional, testat luna trecută. Obiectiv curat, fără ceață sau ciuperci.",
		Specs: [][2]string{{"Tip", "Film 35 mm"}, {"Obiectiv", "50 mm f/1.8"}, {"An fabricație", "1979"}}},
	{Ref: "SV-4815120", Title: "Masă din lemn masiv, 6 persoane", Cat: "mobilier", Cond: models.ConditionUsed, User: "ioana", Area: "Mănăștur",
		Price: 950, Offers: true, Views: 74, Images: 2, Tint: 1, HoursAgo: 8 * 24,
		Desc:  "Urme minore de folosință pe blat. Picioarele se demontează pentru transport.",
		Specs: [][2]string{{"Material", "Stejar masiv"}, {"Dimensiuni", "180 × 90 cm"}, {"Locuri", "6"}}},
	{Ref: "SV-4822501", Title: "Ghiveci ceramic lucrat manual, Ø22 cm", Cat: "gradina", Cond: models.ConditionNew, User: "radu", Area: "Andrei Mureșanu",
		Price: 85, Views: 41, Images: 1, Tint: 0, HoursAgo: 2,
		Desc:  "Glazură mată, cu orificiu de scurgere. Disponibil în mai multe culori.",
		Specs: [][2]string{{"Diametru", "22 cm"}, {"Material", "Ceramică glazurată"}, {"Bucăți disponibile", "4"}}},

	{Ref: "SV-4823001", Title: "Samsung Galaxy S22 Ultra, 256 GB, verde", Cat: "telefoane", Cond: models.ConditionLikeNew, User: "andrei", Area: "Mănăștur",
		Price: 2900, Offers: true, Views: 233, Images: 3, Tint: 2, HoursAgo: 30,
		Desc:  "Telefon folosit un an, mereu cu folie și husă. Vine cu S Pen, încărcător original și cutie.",
		Specs: [][2]string{{"Memorie", "256 GB"}, {"RAM", "12 GB"}, {"Culoare", "Verde"}, {"Garanție", "Până în martie 2027"}}},
	{Ref: "SV-4823002", Title: "Laptop Lenovo ThinkPad T14 Gen 2, i5, 16 GB", Cat: "laptopuri", Cond: models.ConditionUsed, User: "mihai", Area: "Grigorescu",
		Price: 2400, Offers: true, Views: 157, Images: 2, Tint: 3, HoursAgo: 50,
		Desc:  "Laptop de birou, baterie bună (aprox. 6 ore). Tastatură fără urme, SSD de 512 GB, Windows 11 Pro licențiat.",
		Specs: [][2]string{{"Procesor", "Intel Core i5-1135G7"}, {"RAM", "16 GB"}, {"Stocare", "512 GB SSD"}, {"Diagonală", "14\""}}},
	{Ref: "SV-4823003", Title: "Televizor LG OLED 55\" C1, 4K, Smart TV", Cat: "tv-audio", Cond: models.ConditionUsed, User: "elena", Area: "Bună Ziua",
		Price: 3800, Offers: true, Promo: true, Views: 402, Images: 2, Tint: 0, HoursAgo: 26,
		Desc:  "Imagine impecabilă, fără burn-in. Vând pentru că m-am mutat într-un apartament mai mic. Telecomanda Magic inclusă.",
		Specs: [][2]string{{"Diagonală", "139 cm"}, {"Rezoluție", "4K UHD"}, {"An", "2021"}}},
	{Ref: "SV-4823004", Title: "PlayStation 5 cu două controllere și 3 jocuri", Cat: "console-jocuri", Cond: models.ConditionLikeNew, User: "andrei", Area: "Mănăștur",
		Price: 2200, Offers: true, Views: 611, Images: 3, Tint: 1, HoursAgo: 60, Status: models.ListingStatusReserved,
		Desc:  "Consola cu unitate optică, două controllere DualSense și jocurile FIFA 23, Spider-Man și Gran Turismo 7.",
		Specs: [][2]string{{"Versiune", "Standard (cu disc)"}, {"Controllere", "2"}, {"Jocuri incluse", "3"}}},
	{Ref: "SV-4823005", Title: "Mașină de spălat Bosch Serie 6, 8 kg", Cat: "electrocasnice", Cond: models.ConditionUsed, User: "ana", Area: "Zorilor",
		Price: 1100, Views: 88, Images: 1, Tint: 2, HoursAgo: 72,
		Desc:  "Funcționează perfect, clasa energetică A+++. Se vinde din cauza mutării. Transport posibil contra cost.",
		Specs: [][2]string{{"Capacitate", "8 kg"}, {"Rotații", "1400 rpm"}, {"Clasă energetică", "A+++"}}},
	{Ref: "SV-4823006", Title: "Dacia Logan 1.5 dCi 2015, 160 000 km", Cat: "autoturisme", Cond: models.ConditionUsed, User: "mihai", Area: "Grigorescu",
		Price: 27500, Offers: true, Views: 820, Images: 3, Tint: 3, HoursAgo: 96,
		Desc:  "Proprietar din 2017, revizii la zi, distribuție schimbată la 150 000 km. ITP valabil până în 2027.",
		Specs: [][2]string{{"An fabricație", "2015"}, {"Kilometraj", "160 000 km"}, {"Combustibil", "Diesel"}, {"Cutie", "Manuală"}, {"Culoare", "Alb"}}},
	{Ref: "SV-4823007", Title: "Anvelope de iarnă Michelin 205/55 R16", Cat: "anvelope-jante", Cond: models.ConditionUsed, User: "radu", Area: "Mărăști",
		Price: 900, Offers: true, Views: 64, Images: 1, Tint: 0, HoursAgo: 120,
		Desc:  "Set de 4 anvelope Michelin Alpin 6, profil 6 mm, folosite un singur sezon.",
		Specs: [][2]string{{"Dimensiune", "205/55 R16"}, {"Profil", "6 mm"}, {"Bucăți", "4"}}},
	{Ref: "SV-4823008", Title: "Trotinetă electrică Xiaomi Mi Pro 2", Cat: "motociclete", Cond: models.ConditionUsed, User: "elena", Area: "Iris",
		Price: 1300, Offers: true, Views: 143, Images: 2, Tint: 1, HoursAgo: 14,
		Desc:  "Autonomie reală de aproximativ 35 km. Anvelope noi, frâne reglate. Încărcător original inclus.",
		Specs: [][2]string{{"Autonomie", "45 km"}, {"Viteză maximă", "25 km/h"}, {"Kilometraj", "1 900 km"}}},
	{Ref: "SV-4823009", Title: "Garsonieră de închiriat în Gheorgheni, 32 mp", Cat: "apartamente-inchiriat", Cond: models.ConditionLikeNew, User: "ana", Area: "Gheorgheni",
		Price: 1900, Views: 377, Images: 3, Tint: 2, HoursAgo: 40,
		Desc:  "Garsonieră renovată, mobilată și utilată complet, aproape de Iulius Mall. Disponibilă de la 1 noiembrie. Prețul este pe lună.",
		Specs: [][2]string{{"Suprafață", "32 mp"}, {"Etaj", "3 / 4"}, {"Mobilat", "Da"}, {"Garanție", "1 chirie"}}},
	{Ref: "SV-4823010", Title: "Apartament 2 camere în Mărăști, 54 mp", Cat: "apartamente-vanzare", Cond: models.ConditionUsed, User: "mihai", Area: "Mărăști",
		Price: 119000, Currency: models.CurrencyEUR, Offers: true, Promo: true, Views: 905, Images: 3, Tint: 3, HoursAgo: 150,
		Desc:  "Apartament decomandat, etaj 2 din 4, balcon închis, centrală proprie. Aproape de Piața Mărăști și stații de transport.",
		Specs: [][2]string{{"Suprafață utilă", "54 mp"}, {"Compartimentare", "Decomandat"}, {"An construcție", "1985"}, {"Etaj", "2 / 4"}}},
	{Ref: "SV-4823011", Title: "Bibliotecă din lemn cu 5 rafturi, albă", Cat: "mobilier", Cond: models.ConditionUsed, User: "elena", Area: "Bună Ziua",
		Price: 250, Views: 37, Images: 1, Tint: 0, HoursAgo: 10,
		Desc:  "Bibliotecă stabilă, ușor de demontat. Mici urme pe raftul de jos, altfel în stare foarte bună.",
		Specs: [][2]string{{"Dimensiuni", "80 × 30 × 180 cm"}, {"Material", "PAL melaminat"}}},
	{Ref: "SV-4823012", Title: "Bormașină Bosch cu acumulator și set de burghie", Cat: "unelte", Cond: models.ConditionLikeNew, User: "andrei", Area: "Mănăștur",
		Price: 450, Offers: true, Views: 59, Images: 2, Tint: 1, HoursAgo: 80,
		Desc:  "Bosch GSR 18V, două acumulatori, încărcător și valiză. Folosită la câteva lucrări în casă.",
		Specs: [][2]string{{"Tensiune", "18 V"}, {"Acumulatori", "2 × 2 Ah"}}},
	{Ref: "SV-4823013", Title: "Espressor automat DeLonghi Magnifica S", Cat: "bucatarie", Cond: models.ConditionUsed, User: "ioana", Area: "Gheorgheni",
		Price: 1200, Offers: true, Views: 210, Images: 2, Tint: 2, HoursAgo: 15 * 24, Status: models.ListingStatusSold, Buyer: "ana",
		Desc:  "Decalcifiat recent, râșnița funcționează perfect. Face cafea excelentă și spumă de lapte.",
		Specs: [][2]string{{"Tip", "Automat"}, {"Rezervor", "1,8 l"}}},
	{Ref: "SV-4823014", Title: "Geacă de iarnă The North Face, mărimea M", Cat: "haine-barbati", Cond: models.ConditionLikeNew, User: "mihai", Area: "Grigorescu",
		Price: 480, Views: 92, Images: 2, Tint: 3, HoursAgo: 22,
		Desc:  "Geacă cu puf, purtată o iarnă, fără defecte. Culoare neagră, glugă detașabilă.",
		Specs: [][2]string{{"Mărime", "M"}, {"Culoare", "Negru"}, {"Material", "Puf de rață"}}},
	{Ref: "SV-4823015", Title: "Rochie de seară lungă, mărimea 38, bleumarin", Cat: "haine-dama", Cond: models.ConditionLikeNew, User: "elena", Area: "Bună Ziua",
		Price: 220, Offers: true, Views: 48, Images: 2, Tint: 0, HoursAgo: 36,
		Desc:  "Purtată o singură dată la o nuntă. Curățată chimic, fără ajustări.",
		Specs: [][2]string{{"Mărime", "38"}, {"Culoare", "Bleumarin"}}},
	{Ref: "SV-4823016", Title: "Adidași Nike Air Max 90, mărimea 42", Cat: "incaltaminte", Cond: models.ConditionNew, User: "andrei", Area: "Mănăștur",
		Price: 300, Views: 120, Images: 2, Tint: 1, HoursAgo: 7,
		Desc:  "Noi, în cutie, cu etichetă. Am greșit mărimea la comandă și nu i-am mai putut returna.",
		Specs: [][2]string{{"Mărime", "42"}, {"Culoare", "Alb / gri"}}},
	{Ref: "SV-4823017", Title: "Ceas Casio G-Shock GA-2100, negru", Cat: "accesorii-bijuterii", Cond: models.ConditionUsed, User: "radu", Area: "Zorilor",
		Price: 380, Offers: true, Views: 73, Images: 1, Tint: 2, HoursAgo: 55,
		Desc:  "Ceas rezistent la apă, baterie schimbată recent. Curea originală, fără zgârieturi pe geam.",
		Specs: [][2]string{{"Model", "GA-2100-1A1"}, {"Rezistență apă", "200 m"}}},
	{Ref: "SV-4823018", Title: "Cărucior sport pentru copii Chicco, pliabil", Cat: "moda-copii", Cond: models.ConditionUsed, User: "elena", Area: "Bună Ziua",
		Price: 600, Offers: true, Views: 66, Images: 2, Tint: 3, HoursAgo: 100,
		Desc:  "Cărucior ușor, se pliază cu o mână. Husa de ploaie și sacul de picioare sunt incluse.",
		Specs: [][2]string{{"Greutate", "7 kg"}, {"Vârstă", "6 luni – 4 ani"}}},
	{Ref: "SV-4823019", Title: "Chitară acustică Yamaha F310 cu husă", Cat: "instrumente-muzicale", Cond: models.ConditionUsed, User: "ioana", Area: "Gheorgheni",
		Price: 550, Offers: true, Views: 81, Images: 2, Tint: 0, HoursAgo: 28,
		Desc:  "Chitară ideală pentru începători, corzi schimbate luna trecută. Primești și o husă căptușită și un capodastru.",
		Specs: [][2]string{{"Model", "F310"}, {"Corzi", "Metal"}}},
	{Ref: "SV-4823020", Title: "Gantere reglabile 2 × 20 kg cu suport", Cat: "fitness", Cond: models.ConditionUsed, User: "mihai", Area: "Grigorescu",
		Price: 400, Views: 98, Images: 1, Tint: 1, HoursAgo: 20 * 24, Status: models.ListingStatusSold, Buyer: "ioana",
		Desc:  "Discuri din fontă, bare cu filet și piulițe de siguranță. Suportul se poate demonta.",
		Specs: [][2]string{{"Greutate", "2 × 20 kg"}, {"Material", "Fontă"}}},
	{Ref: "SV-4823021", Title: "Cort Quechua pentru 3 persoane, impermeabil", Cat: "camping-drumetii", Cond: models.ConditionUsed, User: "andrei", Area: "Mănăștur",
		Price: 250, Offers: true, Views: 45, Images: 2, Tint: 2, HoursAgo: 45,
		Desc:  "Folosit o singură vară, se montează în 5 minute. Fără găuri, toate țărușii sunt prezenți.",
		Specs: [][2]string{{"Capacitate", "3 persoane"}, {"Greutate", "4,2 kg"}}},
	{Ref: "SV-4823022", Title: "Colecția Harry Potter, 7 volume, Editura Arthur", Cat: "carti", Cond: models.ConditionLikeNew, User: "ana", Area: "Zorilor",
		Price: 280, Views: 52, Images: 1, Tint: 3, HoursAgo: 12,
		Desc:  "Seria completă, ediție cartonată, citite o singură dată. Fără sublinieri sau pagini îndoite.",
		Specs: [][2]string{{"Volume", "7"}, {"Copertă", "Cartonată"}, {"Limbă", "Română"}}},
	{Ref: "SV-4823023", Title: "Meditații matematică pentru Bacalaureat", Cat: "meditatii", Cond: models.ConditionNew, User: "ioana", Area: "Centru",
		Price: 80, Views: 66, Images: 1, Tint: 0, HoursAgo: 6,
		Desc:  "Profesor cu experiență, pregătire pentru examenul de bacalaureat la profilul real și tehnologic. Prețul este pe ședința de 90 de minute.",
		Specs: [][2]string{{"Durată ședință", "90 min"}, {"Nivel", "Liceu"}, {"Online", "Da"}}},
	{Ref: "SV-4823024", Title: "Transport mobilă și mutări în Cluj-Napoca", Cat: "transport-mutari", Cond: models.ConditionNew, User: "mihai", Area: "Someșeni",
		Price: 150, Offers: true, Views: 134, Images: 2, Tint: 1, HoursAgo: 18,
		Desc:  "Duba de 12 mc și doi oameni pentru încărcare. Prețul este pe oră, include transportul în oraș.",
		Specs: [][2]string{{"Volum dubă", "12 mc"}, {"Disponibilitate", "Luni – Sâmbătă"}}},
	{Ref: "SV-4823025", Title: "Programator Go – part-time, remote sau hibrid", Cat: "joburi-it", Cond: models.ConditionNew, User: "radu", Area: "Între Lacuri",
		Price: 6500, Views: 210, Images: 1, Tint: 2, HoursAgo: 66,
		Desc:  "Căutăm un programator Go pentru 20 de ore pe săptămână, lucru la un API REST și integrări. Salariul net lunar este orientativ.",
		Specs: [][2]string{{"Program", "Part-time"}, {"Experiență", "Minim 2 ani"}, {"Locație", "Remote / hibrid"}}},
	{Ref: "SV-4823027", Title: "Bicicletă MTB Rockrider ST 520, roți 27,5\"", Cat: "ciclism", Cond: models.ConditionUsed, User: "andrei", Area: "Gruia",
		Price: 1150, Offers: true, Views: 87, Images: 2, Tint: 2, HoursAgo: 26,
		Desc:  "Cadru din aluminiu mărimea M, frâne pe disc hidraulice, furcă cu suspensie revizuită. Ideală pentru trasee în Făget.",
		Specs: [][2]string{{"Marcă", "Rockrider"}, {"Mărime cadru", "M"}, {"Roți", "27,5\""}, {"Viteze", "9"}}},
	{Ref: "SV-4823026", Title: "Monitor Dell UltraSharp 27\" 4K USB-C", Cat: "laptopuri", Cond: models.ConditionUsed, User: "andrei", Area: "Gruia",
		Price: 1350, Offers: true, Views: 102, Images: 2, Tint: 3, HoursAgo: 9 * 24, Status: models.ListingStatusSold, Buyer: "radu",
		Desc:  "Monitor calibrat din fabrică, fără pixeli morți. Încarcă laptopul prin USB-C la 90 W.",
		Specs: [][2]string{{"Diagonală", "27\""}, {"Rezoluție", "3840 × 2160"}}},
}

// seedListings seeds ~30 demo listings with generated images, favorites,
// saved searches, reviews, transactions and reports. Idempotent: every row
// is looked up first (listings by ref).
func seedListings(db *gorm.DB, cfg *config.Config, users map[string]models.User) error {
	store, err := storage.NewLocal(cfg.UploadDir)
	if err != nil {
		return err
	}
	cats := map[string]uint{}
	var all []models.Category
	if err := db.Find(&all).Error; err != nil {
		return err
	}
	for _, c := range all {
		cats[c.Slug] = c.ID
	}

	now := time.Now().UTC()
	byRef := map[string]models.Listing{}
	created := 0
	for i, d := range seedListingsData {
		if n := utf8.RuneCountInString(d.Title); n < 16 || n > 80 {
			return fmt.Errorf("seed: title length %d: %q", n, d.Title)
		}
		var l models.Listing
		err := db.Unscoped().Where("ref = ?", d.Ref).First(&l).Error
		if err == nil {
			byRef[d.Ref] = l
			continue
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		catID, ok := cats[d.Cat]
		if !ok {
			return fmt.Errorf("seed: unknown category %q", d.Cat)
		}
		owner, ok := users[d.User]
		if !ok {
			return fmt.Errorf("seed: unknown user %q", d.User)
		}
		area := seedAreas[d.Area]
		published := now.Add(-time.Duration(d.HoursAgo * float64(time.Hour)))
		expires := published.Add(models.ListingLifetime)
		status := d.Status
		if status == "" {
			status = models.ListingStatusActive
		}
		currency := d.Currency
		if currency == "" {
			currency = models.CurrencyRON
		}
		l = models.Listing{
			UserID: owner.ID, CategoryID: catID, Title: d.Title, Description: d.Desc, Price: d.Price,
			Currency: currency, Condition: d.Cond, AcceptsOffers: d.Offers, Status: status,
			City: "Cluj-Napoca", Area: d.Area,
			Lat:        area[0] + float64(i%5-2)*0.0012,
			Lng:        area[1] + float64(i%3-1)*0.0015,
			ViewsCount: d.Views, IsPromoted: d.Promo, PublishedAt: &published, ExpiresAt: &expires, Ref: d.Ref,
			CreatedAt: published, UpdatedAt: published,
		}
		if d.Buyer != "" {
			b := users[d.Buyer].ID
			l.BuyerID = &b
		}
		for j, s := range d.Specs {
			l.Specs = append(l.Specs, models.ListingSpec{Key: s[0], Value: s[1], SortOrder: j})
		}
		if err := db.Omit("User", "Category", "Buyer").Create(&l).Error; err != nil {
			return err
		}
		for j := 0; j < d.Images; j++ {
			data, err := placeholderPNG(seedTints[(d.Tint+j)%len(seedTints)], j)
			if err != nil {
				return err
			}
			path, err := store.Save(context.Background(), fmt.Sprintf("listings/%d", l.ID), "seed.png", bytes.NewReader(data))
			if err != nil {
				return err
			}
			img := models.ListingImage{ListingID: l.ID, URL: path, SortOrder: j, Width: 800, Height: 600}
			if err := db.Create(&img).Error; err != nil {
				return err
			}
		}
		if status == models.ListingStatusSold {
			t := models.Transaction{ListingID: l.ID, SellerID: owner.ID, BuyerID: l.BuyerID, Amount: d.Price, Currency: currency,
				CreatedAt: published.Add(48 * time.Hour)}
			if err := db.Create(&t).Error; err != nil {
				return err
			}
		}
		byRef[d.Ref] = l
		created++
	}
	log.Printf("seed: %d listings (%d new)", len(byRef), created)

	// Favorites (price_at_save > price ⇒ "Preț redus" badge).
	favs := []struct {
		User, Ref   string
		PriceAtSave float64
	}{
		{"ioana", "SV-4819554", 1350}, {"ioana", "SV-4822047", 690}, {"ioana", "SV-4823003", 3800},
		{"ioana", "SV-4823004", 2300}, {"radu", "SV-4821093", 850}, {"ana", "SV-4822310", 2100},
		{"mihai", "SV-4821093", 850}, {"elena", "SV-4823001", 2900}, {"andrei", "SV-4823019", 550},
	}
	for _, f := range favs {
		l, ok := byRef[f.Ref]
		if !ok {
			continue
		}
		uid := users[f.User].ID
		var n int64
		db.Model(&models.Favorite{}).Where("user_id = ? AND listing_id = ?", uid, l.ID).Count(&n)
		if n > 0 {
			continue
		}
		if err := db.Create(&models.Favorite{UserID: uid, ListingID: l.ID, PriceAtSave: f.PriceAtSave}).Error; err != nil {
			return err
		}
		if err := db.Model(&models.Listing{}).Where("id = ?", l.ID).
			UpdateColumn("favorites_count", gorm.Expr("favorites_count + 1")).Error; err != nil {
			return err
		}
	}

	// Saved searches for ioana.
	ioana := users["ioana"].ID
	f := func(v float64) *float64 { return &v }
	b := func(v bool) *bool { return &v }
	cat := func(slug string) *uint {
		if id, ok := cats[slug]; ok {
			return &id
		}
		return nil
	}
	searches := []models.SavedSearch{
		{Query: "bicicletă", CategoryID: cat("sport-hobby"), MaxPrice: f(1500), City: "Cluj-Napoca", RadiusKm: f(5), AlertsEnabled: true},
		{Query: "iphone", CategoryID: cat("telefoane"), MinPrice: f(1000), MaxPrice: f(2500), City: "Cluj-Napoca", RadiusKm: f(10),
			AcceptsOffers: b(true), AlertsEnabled: true},
		{Query: "canapea", AlertsEnabled: false},
	}
	seen := []time.Duration{3 * 24 * time.Hour, 2 * 24 * time.Hour, time.Hour}
	for i, s := range searches {
		var n int64
		db.Model(&models.SavedSearch{}).Where("user_id = ? AND query = ?", ioana, s.Query).Count(&n)
		if n > 0 {
			continue
		}
		s.UserID = ioana
		t := now.Add(-seen[i])
		s.LastSeenAt = &t
		if err := db.Omit("User", "Category").Create(&s).Error; err != nil {
			return err
		}
	}

	// Reviews.
	reviews := []struct {
		Reviewer, Seller, Ref string
		Rating                int
		Comment               string
	}{
		{"ana", "ioana", "SV-4823013", 5, "Produsul corespundea descrierii. Predare rapidă, comunicare clară."},
		{"andrei", "ioana", "", 5, "Foarte amabilă, a răspuns repede la toate întrebările."},
		{"elena", "ioana", "", 4, "Totul în regulă, recomand."},
		{"ioana", "mihai", "SV-4823020", 5, "Gantere exact ca în poze, vânzător serios."},
		{"radu", "andrei", "SV-4823026", 4, "Monitor în stare foarte bună, a întârziat puțin la întâlnire."},
		{"ana", "radu", "", 5, "Telefon în stare foarte bună, cu factură și cutie. Recomand."},
		{"mihai", "radu", "", 4, "Comunicare bună, preț corect."},
	}
	for _, r := range reviews {
		rid, sid := users[r.Reviewer].ID, users[r.Seller].ID
		q := db.Model(&models.Review{}).Where("reviewer_id = ? AND seller_id = ?", rid, sid)
		var lid *uint
		if r.Ref != "" {
			if l, ok := byRef[r.Ref]; ok {
				id := l.ID
				lid = &id
				q = q.Where("listing_id = ?", id)
			}
		} else {
			q = q.Where("listing_id IS NULL")
		}
		var n int64
		q.Count(&n)
		if n > 0 {
			continue
		}
		if err := db.Create(&models.Review{ListingID: lid, ReviewerID: rid, SellerID: sid, Rating: r.Rating, Comment: r.Comment}).Error; err != nil {
			return err
		}
	}

	// Reports.
	reports := []struct{ Reporter, Ref, Reason, Details string }{
		{"elena", "SV-4823008", models.ReportReasonDuplicate, "Același anunț apare de două ori cu alte poze."},
		{"mihai", "SV-4823009", models.ReportReasonScam, "Mi s-a cerut avans înainte de vizionare."},
	}
	for _, r := range reports {
		l, ok := byRef[r.Ref]
		if !ok {
			continue
		}
		uid := users[r.Reporter].ID
		var n int64
		db.Model(&models.Report{}).Where("listing_id = ? AND reporter_id = ?", l.ID, uid).Count(&n)
		if n > 0 {
			continue
		}
		lid := l.ID
		if err := db.Create(&models.Report{ListingID: &lid, ReporterID: uid, Reason: r.Reason, Details: r.Details,
			Status: models.ReportStatusOpen}).Error; err != nil {
			return err
		}
	}
	return nil
}

// placeholderPNG draws an 800×600 tint with a darker centered rectangle.
func placeholderPNG(bg color.RGBA, variant int) ([]byte, error) {
	img := image.NewRGBA(image.Rect(0, 0, 800, 600))
	draw.Draw(img, img.Bounds(), &image.Uniform{C: bg}, image.Point{}, draw.Src)
	shade := func(v uint8) uint8 { return uint8(float64(v) * 0.86) }
	fg := color.RGBA{shade(bg.R), shade(bg.G), shade(bg.B), 0xFF}
	w, h := 360-variant*40, 240-variant*30
	rect := image.Rect(400-w/2, 300-h/2, 400+w/2, 300+h/2)
	draw.Draw(img, rect, &image.Uniform{C: fg}, image.Point{}, draw.Src)
	var buf bytes.Buffer
	enc := png.Encoder{CompressionLevel: png.BestCompression}
	if err := enc.Encode(&buf, img); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}
