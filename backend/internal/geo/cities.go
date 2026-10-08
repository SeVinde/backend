package geo

import (
	"strings"

	"golang.org/x/text/runes"
	"golang.org/x/text/transform"
	"golang.org/x/text/unicode/norm"
	"unicode"
)

// City is a Romanian city with its county and center coordinates.
type City struct {
	Name   string  `json:"name"`
	County string  `json:"county"`
	Lat    float64 `json:"lat"`
	Lng    float64 `json:"lng"`
}

// Cities are the ~40 largest Romanian cities (hardcoded, GET /cities).
var Cities = []City{
	{"București", "București", 44.4268, 26.1025},
	{"Cluj-Napoca", "Cluj", 46.7712, 23.6236},
	{"Timișoara", "Timiș", 45.7489, 21.2087},
	{"Iași", "Iași", 47.1585, 27.6014},
	{"Constanța", "Constanța", 44.1598, 28.6348},
	{"Craiova", "Dolj", 44.3302, 23.7949},
	{"Brașov", "Brașov", 45.6427, 25.5887},
	{"Galați", "Galați", 45.4353, 28.0080},
	{"Ploiești", "Prahova", 44.9365, 26.0129},
	{"Oradea", "Bihor", 47.0465, 21.9189},
	{"Brăila", "Brăila", 45.2692, 27.9575},
	{"Arad", "Arad", 46.1866, 21.3123},
	{"Pitești", "Argeș", 44.8565, 24.8692},
	{"Sibiu", "Sibiu", 45.7983, 24.1256},
	{"Bacău", "Bacău", 46.5670, 26.9146},
	{"Târgu Mureș", "Mureș", 46.5425, 24.5575},
	{"Baia Mare", "Maramureș", 47.6567, 23.5850},
	{"Buzău", "Buzău", 45.1500, 26.8333},
	{"Botoșani", "Botoșani", 47.7486, 26.6694},
	{"Satu Mare", "Satu Mare", 47.7920, 22.8850},
	{"Râmnicu Vâlcea", "Vâlcea", 45.1047, 24.3756},
	{"Suceava", "Suceava", 47.6514, 26.2556},
	{"Piatra Neamț", "Neamț", 46.9275, 26.3708},
	{"Drobeta-Turnu Severin", "Mehedinți", 44.6369, 22.6597},
	{"Focșani", "Vrancea", 45.6967, 27.1858},
	{"Târgu Jiu", "Gorj", 45.0342, 23.2747},
	{"Tulcea", "Tulcea", 45.1716, 28.7914},
	{"Târgoviște", "Dâmbovița", 44.9254, 25.4567},
	{"Bistrița", "Bistrița-Năsăud", 47.1333, 24.5000},
	{"Reșița", "Caraș-Severin", 45.3008, 21.8892},
	{"Slatina", "Olt", 44.4300, 24.3711},
	{"Alba Iulia", "Alba", 46.0667, 23.5833},
	{"Călărași", "Călărași", 44.2000, 27.3333},
	{"Giurgiu", "Giurgiu", 43.9037, 25.9699},
	{"Deva", "Hunedoara", 45.8833, 22.9000},
	{"Hunedoara", "Hunedoara", 45.7500, 22.9000},
	{"Zalău", "Sălaj", 47.1911, 23.0572},
	{"Sfântu Gheorghe", "Covasna", 45.8636, 25.7875},
	{"Vaslui", "Vaslui", 46.6381, 27.7292},
	{"Slobozia", "Ialomița", 44.5639, 27.3661},
	{"Alexandria", "Teleorman", 43.9686, 25.3333},
	{"Miercurea Ciuc", "Harghita", 46.3594, 25.8017},
	{"Turda", "Cluj", 46.5667, 23.7833},
	{"Mediaș", "Sibiu", 46.1667, 24.3500},
}

// Fold lowercases s and removes diacritics ("Iași" -> "iasi").
func Fold(s string) string {
	t := transform.Chain(norm.NFD, runes.Remove(runes.In(unicode.Mn)), norm.NFC)
	out, _, err := transform.String(t, s)
	if err != nil {
		out = s
	}
	return strings.ToLower(strings.TrimSpace(out))
}

// FindCity looks a city up by name (case- and diacritics-insensitive).
func FindCity(name string) (City, bool) {
	f := Fold(name)
	for _, c := range Cities {
		if Fold(c.Name) == f {
			return c, true
		}
	}
	return City{}, false
}
