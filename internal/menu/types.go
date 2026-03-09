// Package menu handles tree-structured menu management.
package menu

// CreateMenuRequest is the request body for creating a menu item.
type CreateMenuRequest struct {
	ParentID int64  `json:"parent_id"`
	Name     string `json:"name"`
	Type     int16  `json:"type"` // 1=目录, 2=菜单, 3=按钮
	Path     string `json:"path"`
	Icon     string `json:"icon"`
	Sort     int32  `json:"sort"`
	Perms    string `json:"perms"`
	Status   int16  `json:"status"`
}

// UpdateMenuRequest is the request body for updating a menu item.
type UpdateMenuRequest struct {
	ParentID int64  `json:"parent_id"`
	Name     string `json:"name"`
	Type     int16  `json:"type"`
	Path     string `json:"path"`
	Icon     string `json:"icon"`
	Sort     int32  `json:"sort"`
	Perms    string `json:"perms"`
	Status   int16  `json:"status"`
}

// Tree represents a menu node with its children.
type Tree struct {
	ID       int64  `json:"id"`
	ParentID int64  `json:"parent_id"`
	Name     string `json:"name"`
	Type     int16  `json:"type"`
	Path     string `json:"path"`
	Icon     string `json:"icon"`
	Sort     int32  `json:"sort"`
	Perms    string `json:"perms"`
	Status   int16  `json:"status"`
	Children []Tree `json:"children"`
}
