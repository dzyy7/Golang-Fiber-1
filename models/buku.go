package models

type Buku struct {
	ID			uint `gorm:"primaryKey" json:"id"`
	Judul       string `json:"judul"`
	Penulis     string `json:"penulis"`
	IsAvailable bool `json:"tersedia"`
}