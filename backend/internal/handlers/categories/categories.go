// Package categories exposes GET /categories (active category tree).
package categories

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"sevinde/internal/app"
	"sevinde/internal/httpx"
	"sevinde/internal/models"
)

// Register mounts GET /categories.
func Register(api *gin.RouterGroup, deps app.Deps) {
	api.GET("/categories", func(c *gin.Context) {
		tree, err := Tree(deps.DB.WithContext(c.Request.Context()))
		if err != nil {
			httpx.Internal(c, err)
			return
		}
		c.JSON(http.StatusOK, gin.H{"items": tree})
	})
}

// Node is a category in the tree response.
type Node struct {
	ID        uint   `json:"id"`
	ParentID  *uint  `json:"parent_id"`
	Name      string `json:"name"`
	Slug      string `json:"slug"`
	Icon      string `json:"icon"`
	SortOrder int    `json:"sort_order"`
	Children  []Node `json:"children"`
}

// Tree loads the active categories ordered by sort_order and builds the tree.
// Children of inactive parents are dropped.
func Tree(db *gorm.DB) ([]Node, error) {
	var cats []models.Category
	if err := db.Where("is_active = ?", true).Order("sort_order, name, id").Find(&cats).Error; err != nil {
		return nil, err
	}
	byParent := map[uint][]models.Category{}
	var roots []models.Category
	for _, c := range cats {
		if c.ParentID == nil {
			roots = append(roots, c)
		} else {
			byParent[*c.ParentID] = append(byParent[*c.ParentID], c)
		}
	}
	var build func(c models.Category, depth int) Node
	build = func(c models.Category, depth int) Node {
		n := Node{ID: c.ID, ParentID: c.ParentID, Name: c.Name, Slug: c.Slug, Icon: c.Icon, SortOrder: c.SortOrder, Children: []Node{}}
		if depth < 5 {
			for _, ch := range byParent[c.ID] {
				n.Children = append(n.Children, build(ch, depth+1))
			}
		}
		return n
	}
	out := make([]Node, 0, len(roots))
	for _, r := range roots {
		out = append(out, build(r, 0))
	}
	return out, nil
}

// DescendantIDs returns id plus the ids of all its (active or not) subcategories.
// Useful for "category_id includes subcategories" filters.
func DescendantIDs(db *gorm.DB, id uint) ([]uint, error) {
	var cats []models.Category
	if err := db.Select("id, parent_id").Find(&cats).Error; err != nil {
		return nil, err
	}
	children := map[uint][]uint{}
	for _, c := range cats {
		if c.ParentID != nil {
			children[*c.ParentID] = append(children[*c.ParentID], c.ID)
		}
	}
	out := []uint{id}
	seen := map[uint]bool{id: true}
	for i := 0; i < len(out); i++ {
		for _, ch := range children[out[i]] {
			if !seen[ch] {
				seen[ch] = true
				out = append(out, ch)
			}
		}
	}
	return out, nil
}
