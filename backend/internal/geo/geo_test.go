package geo

import (
	"math"
	"testing"
)

func TestHaversine(t *testing.T) {
	// București -> Cluj-Napoca ≈ 324 km great-circle.
	d := Haversine(44.4268, 26.1025, 46.7712, 23.6236)
	if math.Abs(d-324) > 5 {
		t.Fatalf("unexpected distance %.1f", d)
	}
	if Haversine(46.77, 23.62, 46.77, 23.62) != 0 {
		t.Fatal("same point must be 0")
	}
	// 1 degree of latitude ≈ 111.2 km
	if d := Haversine(0, 0, 1, 0); math.Abs(d-111.19) > 0.1 {
		t.Fatalf("1° lat = %.2f", d)
	}
}

func TestBoundingBox(t *testing.T) {
	lat, lng := 46.7712, 23.6236
	minLat, maxLat, minLng, maxLng := BoundingBox(lat, lng, 10)
	if !(minLat < lat && lat < maxLat && minLng < lng && lng < maxLng) {
		t.Fatal("center not inside box")
	}
	if d := Haversine(lat, lng, maxLat, lng); math.Abs(d-10) > 0.01 {
		t.Fatalf("north edge at %.3f km", d)
	}
	if d := Haversine(lat, lng, lat, maxLng); d < 9.99 {
		t.Fatalf("east edge at %.3f km must be >= radius", d)
	}
}

func TestCities(t *testing.T) {
	if len(Cities) < 40 {
		t.Fatalf("expected ~40 cities, got %d", len(Cities))
	}
	c, ok := FindCity("iasi")
	if !ok || c.Name != "Iași" {
		t.Fatalf("FindCity(iasi) = %v %v", c, ok)
	}
	if _, ok := FindCity("Atlantis"); ok {
		t.Fatal("unexpected city")
	}
}
