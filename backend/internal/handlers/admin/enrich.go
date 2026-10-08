package admin

import (
	"gorm.io/gorm"

	"sevinde/internal/models"
	"sevinde/internal/serialize"
)

// enrich adds the derived keys to rows: "<rel>_name"/"<rel>_title" for every
// relation to users, listings or categories, cover_url for listings and
// listings_count for users. Lookups ignore soft deletion.
func (h *handler) enrich(db *gorm.DB, t *Table, rows []map[string]any) {
	if len(rows) == 0 {
		return
	}
	// Group the relation columns by target table to issue one query each.
	type relCol struct{ col, key string }
	byTable := map[string][]relCol{}
	for _, c := range t.Columns {
		if c.Relation != nil && c.Relation.DisplayKey != "" {
			byTable[c.Relation.Table] = append(byTable[c.Relation.Table], relCol{c.Name, c.Relation.DisplayKey})
		}
	}
	for table, cols := range byTable {
		seen := map[uint]bool{}
		var ids []uint
		for _, r := range rows {
			for _, rc := range cols {
				if id := asUint(r[rc.col]); id != 0 && !seen[id] {
					seen[id] = true
					ids = append(ids, id)
				}
			}
		}
		labels := lookupLabels(db, table, labelFields[table], ids)
		for _, r := range rows {
			for _, rc := range cols {
				if id := asUint(r[rc.col]); id != 0 {
					r[rc.key] = labels[id]
				} else {
					r[rc.key] = nil
				}
			}
		}
	}

	ids := make([]uint, 0, len(rows))
	for _, r := range rows {
		ids = append(ids, asUint(r["id"]))
	}
	switch t.Name {
	case "listings":
		var imgs []models.ListingImage
		db.Where("listing_id IN ?", ids).Order("sort_order ASC, id ASC").Find(&imgs)
		cover := map[uint]string{}
		for _, img := range imgs {
			if _, ok := cover[img.ListingID]; !ok {
				cover[img.ListingID] = serialize.AbsURL(img.URL)
			}
		}
		for _, r := range rows {
			r["cover_url"] = cover[asUint(r["id"])]
		}
	case "users":
		var counts []struct {
			UserID uint
			N      int64
		}
		db.Model(&models.Listing{}).Select("user_id, COUNT(*) AS n").
			Where("user_id IN ?", ids).Group("user_id").Scan(&counts)
		byUser := map[uint]int64{}
		for _, c := range counts {
			byUser[c.UserID] = c.N
		}
		for _, r := range rows {
			r["listings_count"] = byUser[asUint(r["id"])]
		}
	}
}

// lookupLabels returns id -> label column for ids of table (raw table query,
// so soft-deleted rows are included).
func lookupLabels(db *gorm.DB, table, labelCol string, ids []uint) map[uint]string {
	out := map[uint]string{}
	if len(ids) == 0 || labelCol == "" {
		return out
	}
	var res []struct {
		ID    uint
		Label string
	}
	db.Table(table).Select("id, "+labelCol+" AS label").Where("id IN ?", ids).Scan(&res)
	for _, r := range res {
		out[r.ID] = r.Label
	}
	return out
}

func asUint(v any) uint {
	switch x := v.(type) {
	case uint:
		return x
	case int:
		return uint(x)
	case int64:
		return uint(x)
	case uint64:
		return uint(x)
	}
	return 0
}
